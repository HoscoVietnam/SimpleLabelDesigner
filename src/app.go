package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	sldapi "github.com/withcoresystem/sld/internal/api"
	"github.com/withcoresystem/sld/internal/branding"
	"github.com/withcoresystem/sld/internal/secret"
	"github.com/withcoresystem/sld/internal/status"
	"github.com/withcoresystem/sld/internal/store"
	"github.com/withcoresystem/sld/pkg/dataset"
	sldexport "github.com/withcoresystem/sld/pkg/export"
	"github.com/withcoresystem/sld/pkg/label"
	"github.com/withcoresystem/sld/pkg/labelcode"
	"github.com/withcoresystem/sld/pkg/print"
	"github.com/withcoresystem/sld/pkg/render"
	sldvalidate "github.com/withcoresystem/sld/pkg/validate"
)

const appVersion = branding.Version

// AppInfo describes the running application.
type AppInfo struct {
	Name          string `json:"name"`
	Company       string `json:"company"`
	Product       string `json:"product"`
	Version       string `json:"version"`
	Copyright     string `json:"copyright"`
	Website       string `json:"website"`
	Email         string `json:"email"`
	Platform      string `json:"platform"`
	UILanguage    string `json:"uiLanguage"`
	Theme         string `json:"theme"`
	Storage       string `json:"storage"`
	WorkspacePath string `json:"workspacePath"`
	ConfigDir     string `json:"configDir"`
}

// Preview is a rendered label preview returned to the frontend.
type Preview struct {
	DataURL  string `json:"dataUrl"`
	WidthPx  int    `json:"widthPx"`
	HeightPx int    `json:"heightPx"`
	DPI      int    `json:"dpi"`
	RenderMS int64  `json:"renderMs"`
}

// PagePreview is a rendered media page (sheet or multi-up roll).
type PagePreview struct {
	DataURL       string  `json:"dataUrl"`
	WidthPx       int     `json:"widthPx"`
	HeightPx      int     `json:"heightPx"`
	DPI           int     `json:"dpi"`
	MediaWidthMM  float64 `json:"mediaWidthMm"`
	MediaHeightMM float64 `json:"mediaHeightMm"`
	Columns       int     `json:"columns"`
	Rows          int     `json:"rows"`
}

// PrinterCodeFile is a printer program read from disk.
type PrinterCodeFile struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Format string `json:"format"`
}

// PrinterCodeImport is a parsed ZPL/EPL/TSPL program.
type PrinterCodeImport struct {
	Template *label.Template `json:"template"`
	Format   string          `json:"format"`
	Warnings []string        `json:"warnings"`
}

// PrintCheck describes whether the same label was already printed.
type PrintCheck struct {
	Duplicate     bool   `json:"duplicate"`
	LastPrintedAt string `json:"lastPrintedAt,omitempty"`
	LastPrinter   string `json:"lastPrinter,omitempty"`
}

// BatchPrintCheck describes duplicate/previously printed records in a batch.
type BatchPrintCheck struct {
	Total          int   `json:"total"`
	DuplicateCount int   `json:"duplicateCount"`
	PrintedCount   int   `json:"printedCount"`
	DuplicateRows  []int `json:"duplicateRows,omitempty"`
	PrintedRows    []int `json:"printedRows,omitempty"`
}

// APIInfo describes the local integration API.
type APIInfo struct {
	URL     string `json:"url"`
	Token   string `json:"token"`
	Running bool   `json:"running"`
	Enabled bool   `json:"enabled"`
}

// App is the Wails binding surface. Keep this thin: real work lives in pkg/.
type App struct {
	ctx           context.Context
	mu            sync.RWMutex
	template      *label.Template
	store         *store.Store
	vault         *secret.Vault
	initialFile   string
	currentPath   string
	apiMu         sync.Mutex
	apiServer     *sldapi.Server
	apiEnabled    bool
	apiToken      string
	workspacePath string
	configDir     string

	connectorStop    chan struct{}
	connectorMu      sync.Mutex
	connectorRunning map[string]bool

	dirty       bool
	allowClose  bool
	printCancel atomic.Bool
}

// NewApp creates a new application.
func NewApp() *App {
	return &App{
		template:         label.BlankTemplate(),
		connectorStop:    make(chan struct{}),
		connectorRunning: map[string]bool{},
	}
}

// SetInitialFile asks the app to open a .sld file at startup.
func (a *App) SetInitialFile(path string) {
	a.initialFile = path
}

// SetDirty records whether the current document has unsaved changes.
func (a *App) SetDirty(dirty bool) {
	a.mu.Lock()
	a.dirty = dirty
	a.mu.Unlock()
}

// ConfirmClose allows the next close attempt and quits the app.
func (a *App) ConfirmClose() {
	a.mu.Lock()
	a.allowClose = true
	a.mu.Unlock()
	wailsruntime.Quit(a.ctx)
}

func (a *App) beforeClose(_ context.Context) bool {
	a.mu.RLock()
	dirty := a.dirty
	allow := a.allowClose
	a.mu.RUnlock()
	if !dirty || allow {
		return false
	}
	if a.ctx != nil {
		wailsruntime.EventsEmit(a.ctx, "sld:before-close")
	}
	return true
}

// startHeadless initializes the app without Wails for service/CLI mode.
func (a *App) startHeadless() error {
	a.ctx = context.Background()
	path, err := store.DefaultPath()
	if err != nil {
		return err
	}
	st, err := store.Open(path)
	if err != nil {
		return err
	}
	a.store = st
	a.workspacePath = path
	if dir, err := os.UserConfigDir(); err == nil {
		a.configDir = filepath.Join(dir, "SLD")
	}
	if vault, err := secret.Load(); err == nil {
		a.vault = vault
	}
	if token, err := sldapi.LoadToken(); err == nil {
		a.apiToken = token
	}
	if enabled, _ := a.store.GetSetting(integrationAPISettingKey); enabled == "1" {
		if err := a.startIntegrationAPI(); err != nil {
			log.Printf("integration API start: %v", err)
		}
	}
	go a.connectorLoop()
	a.writeStatus("running", "Headless service ready")
	return nil
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Establish a blank document before opening the workspace or keyring: on
	// slow/first-run systems those calls can take a moment, and the frontend
	// must never briefly see the demo template.
	a.mu.Lock()
	a.template = label.BlankTemplate()
	a.mu.Unlock()

	path, err := store.DefaultPath()
	if err != nil {
		log.Printf("workspace path: %v (using memory only)", err)
		return
	}
	st, err := store.Open(path)
	if err != nil {
		log.Printf("open workspace %s: %v (using memory only)", path, err)
		return
	}
	a.store = st
	a.workspacePath = path
	if dir, err := os.UserConfigDir(); err == nil {
		a.configDir = filepath.Join(dir, "SLD")
	}
	vault, err := secret.Load()
	if err != nil {
		log.Printf("secret vault: %v (passwords will not be saved)", err)
	} else {
		a.vault = vault
	}

	// Start with a blank label. Workspace templates are still available for
	// Open, automations and the integration API, but launching the app must
	// not silently reopen whichever template was edited last.
	if a.initialFile != "" {
		if _, err := a.openTemplatePath(a.initialFile, false); err != nil {
			log.Printf("open startup file %s: %v", a.initialFile, err)
		}
	}
	token, err := sldapi.LoadToken()
	if err != nil {
		log.Printf("integration API token: %v", err)
	} else {
		a.apiToken = token
		if a.store != nil {
			if enabled, err := a.store.GetSetting(integrationAPISettingKey); err == nil && enabled == "1" {
				if err := a.startIntegrationAPI(); err != nil {
					log.Printf("integration API start: %v", err)
				}
			}
		}
	}
	go a.connectorLoop()
	if err := registerFileAssociation(); err != nil {
		log.Printf("register .sld association: %v", err)
	}
	a.writeStatus("running", "Ready")
}

func (a *App) writeStatus(state, message string) {
	if a == nil {
		return
	}
	_ = status.Write(status.Status{
		State: state, Message: message, Version: appVersion,
		PID: os.Getpid(),
	})
}

func (a *App) shutdown(_ context.Context) {
	a.writeStatus("stopped", "Service stopped")
	if a.connectorStop != nil {
		close(a.connectorStop)
		a.connectorStop = nil
	}
	_ = a.stopIntegrationAPI()
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.store != nil {
		_ = a.store.Close()
		a.store = nil
	}
}

// SetWindowTitle sets the native title to "<document> | Simple Label Designer".
func (a *App) SetWindowTitle(name string) {
	if a.ctx == nil {
		return
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Untitled"
	}
	wailsruntime.WindowSetTitle(a.ctx, name+" | Simple Label Designer")
}

// OpenTemplateFile opens a .sld file using the native picker.
func (a *App) OpenTemplateFile() (*label.Template, error) {
	path, err := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Open label template",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Simple Label Designer (*.sld)", Pattern: "*.sld"},
		},
	})
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, nil
	}
	return a.openTemplatePath(path, true)
}

// OpenTemplatePath opens a template from a trusted local path.
func (a *App) OpenTemplatePath(path string) (*label.Template, error) {
	return a.openTemplatePath(path, true)
}

func (a *App) openTemplatePath(path string, emit bool) (*label.Template, error) {
	t, err := readTemplateFile(path)
	if err != nil {
		return nil, err
	}
	t.Name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	a.mu.Lock()
	a.template = t.Clone()
	a.currentPath = path
	a.mu.Unlock()
	if a.store != nil {
		if err := a.store.SaveTemplate(t); err != nil {
			log.Printf("store opened template: %v", err)
		}
	}
	a.SetWindowTitle(t.Name)
	if emit && a.ctx != nil {
		wailsruntime.EventsEmit(a.ctx, "sld:open-template", t.Clone())
	}
	return t.Clone(), nil
}

// ExportTemplateFile saves the template as a .sld file.
func (a *App) ExportTemplateFile(t *label.Template) (string, error) {
	if t == nil {
		return "", fmt.Errorf("template is nil")
	}
	name := strings.TrimSpace(t.Name)
	if name == "" {
		name = "label"
	}
	folder := a.templateFolderPath()
	if folder != "" {
		_ = os.MkdirAll(folder, 0o755)
	}
	path, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:            "Export label template",
		DefaultFilename:  name + ".sld",
		DefaultDirectory: folder,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Simple Label Designer (*.sld)", Pattern: "*.sld"},
		},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	return a.ExportTemplatePath(path, t)
}

// ExportTemplatePath writes a .sld file without opening a dialog.
func (a *App) ExportTemplatePath(path string, t *label.Template) (string, error) {
	if t == nil {
		return "", fmt.Errorf("template is nil")
	}
	if !strings.EqualFold(filepath.Ext(path), ".sld") {
		path += ".sld"
	}
	exported := t.Clone()
	label.TouchMetadata(exported, time.Now())
	payload, err := json.MarshalIndent(exported, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		return "", err
	}
	a.mu.Lock()
	a.currentPath = path
	a.mu.Unlock()
	return path, nil
}

// ExportPage renders the full media page and saves it as png, jpeg or pdf.
func (a *App) ExportPage(t *label.Template, data map[string]any, format string) (string, error) {
	return a.ExportPageAt(t, data, format, 0)
}

// ExportPages renders every record and saves a multi-page PDF or a ZIP of
// PNG/JPEG files.
func (a *App) ExportPages(t *label.Template, rows []map[string]any, format string) (string, error) {
	return a.exportPages(t, rows, format, 1, len(rows), false)
}

// ExportPagesRange renders records start..end (1-based, inclusive) and saves a
// multi-page PDF or a ZIP of PNG/JPEG files.
func (a *App) ExportPagesRange(t *label.Template, rows []map[string]any, format string, start, end int) (string, error) {
	if len(rows) == 0 {
		return "", fmt.Errorf("no records to export")
	}
	if start < 1 {
		start = 1
	}
	if end < 1 || end > len(rows) {
		end = len(rows)
	}
	if start > end {
		return "", fmt.Errorf("export range %d-%d is invalid", start, end)
	}
	return a.exportPages(t, rows, format, start, end, true)
}

func (a *App) exportPages(t *label.Template, rows []map[string]any, format string, start, end int, forceRange bool) (string, error) {
	if t == nil {
		t = a.CurrentTemplate()
	}
	if t == nil {
		return "", fmt.Errorf("template is nil")
	}
	if len(rows) == 0 {
		return "", fmt.Errorf("no records to export")
	}
	if start < 1 {
		start = 1
	}
	if end < 1 || end > len(rows) {
		end = len(rows)
	}
	if start > end {
		return "", fmt.Errorf("export range %d-%d is invalid", start, end)
	}
	resolvedRows := make([]map[string]any, end-start+1)
	for i, row := range rows[start-1 : end] {
		resolved, err := a.resolveCodeData(t, row, start-1+i, false)
		if err != nil {
			return "", err
		}
		resolvedRows[i] = resolved
	}
	payload, ext, err := sldexport.BytesAllFrom(t, resolvedRows, format, exportBaseName(t.Name), start-1)
	if err != nil {
		return "", err
	}
	name := exportDefaultName(t.Name, format, ext, start, end, len(rows), forceRange)
	var filters []wailsruntime.FileFilter
	switch strings.ToLower(format) {
	case "pdf":
		filters = []wailsruntime.FileFilter{{DisplayName: "PDF document (*.pdf)", Pattern: "*.pdf"}}
	case "png", "jpeg", "jpg", "svg":
		filters = []wailsruntime.FileFilter{{DisplayName: "ZIP archive (*.zip)", Pattern: "*.zip"}}
	default:
		return "", fmt.Errorf("unsupported export format %q", format)
	}
	title := "Export all records"
	if forceRange || start > 1 || end < len(rows) {
		title = "Export records " + strconv.Itoa(start) + "-" + strconv.Itoa(end)
	}
	path, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:           title,
		DefaultFilename: name,
		Filters:         filters,
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	if !strings.EqualFold(filepath.Ext(path), "."+ext) {
		path += "." + ext
	}
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		return "", err
	}
	a.mu.Lock()
	a.currentPath = path
	a.mu.Unlock()
	return path, nil
}

// exportDefaultName builds a collision-free save name: all-records exports get
// "-all", selections get their inclusive record span, and ZIP exports include
// the image format because PNG/SVG/JPEG all share the .zip extension.
func exportDefaultName(templateName, format, ext string, start, end, total int, forceRange bool) string {
	base := exportBaseName(templateName)
	scope := "all"
	if forceRange || start > 1 || end < total {
		scope = strconv.Itoa(start) + "-" + strconv.Itoa(end)
	}
	name := base + "-" + scope
	if strings.EqualFold(ext, "zip") {
		tag := strings.ToLower(strings.TrimSpace(format))
		switch tag {
		case "jpg":
			tag = "jpeg"
		case "":
			tag = "png"
		}
		if tag != "" {
			name += "-" + tag
		}
	}
	return name + "." + ext
}

// ExportPageAt is ExportPage with the record index used by {{serial}}.
func (a *App) ExportPageAt(t *label.Template, data map[string]any, format string, index int) (string, error) {
	if t == nil {
		t = a.CurrentTemplate()
	}
	if t == nil {
		return "", fmt.Errorf("template is nil")
	}
	if resolved, err := a.resolveCodeData(t, data, index, false); err == nil {
		data = resolved
	}
	payload, ext, err := sldexport.BytesAt(t, data, format, index)
	if err != nil {
		return "", err
	}
	name := exportBaseName(t.Name)
	var filters []wailsruntime.FileFilter
	switch strings.ToLower(format) {
	case "png":
		filters = []wailsruntime.FileFilter{{DisplayName: "PNG image (*.png)", Pattern: "*.png"}}
	case "jpeg", "jpg":
		filters = []wailsruntime.FileFilter{{DisplayName: "JPEG image (*.jpg)", Pattern: "*.jpg;*.jpeg"}}
	case "svg":
		filters = []wailsruntime.FileFilter{{DisplayName: "SVG vector (*.svg)", Pattern: "*.svg"}}
	case "pdf":
		filters = []wailsruntime.FileFilter{{DisplayName: "PDF document (*.pdf)", Pattern: "*.pdf"}}
	default:
		return "", fmt.Errorf("unsupported export format %q", format)
	}
	path, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:           "Export label",
		DefaultFilename: name + "." + ext,
		Filters:         filters,
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	if !strings.EqualFold(filepath.Ext(path), "."+ext) {
		path += "." + ext
	}
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		return "", err
	}
	a.mu.Lock()
	a.currentPath = path
	a.mu.Unlock()
	return path, nil
}

func exportBaseName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "label"
	}
	replacer := strings.NewReplacer("/", "-", "\\", "-", ":", "-", "*", "-", "?", "-", "\"", "-", "<", "-", ">", "-", "|", "-")
	name = replacer.Replace(name)
	if name == "" {
		return "label"
	}
	return name
}

// HandleSecondInstance opens a .sld file passed to a second app launch.
func (a *App) HandleSecondInstance(args []string) {
	path := findSLDPath(args)
	if path == "" {
		return
	}
	if _, err := a.openTemplatePath(path, true); err != nil {
		log.Printf("open second-instance file: %v", err)
	}
	if a.ctx != nil {
		wailsruntime.WindowUnminimise(a.ctx)
		wailsruntime.WindowShow(a.ctx)
	}
}

func findSLDPath(args []string) string {
	for _, arg := range args {
		if strings.EqualFold(filepath.Ext(arg), ".sld") {
			return arg
		}
	}
	return ""
}

// GetAppInfo returns application metadata.
func (a *App) GetAppInfo() AppInfo {
	storage := "memory"
	if a.store != nil {
		storage = "sqlite"
	}
	return AppInfo{
		Name:          branding.ProductShort,
		Company:       branding.Company,
		Product:       branding.Product,
		Version:       appVersion,
		Copyright:     branding.Copyright,
		Website:       branding.Website,
		Email:         branding.Email,
		Platform:      runtime.GOOS + "/" + runtime.GOARCH,
		UILanguage:    "en",
		Theme:         "light",
		Storage:       storage,
		WorkspacePath: a.workspacePath,
		ConfigDir:     a.configDir,
	}
}

// GetTemplate returns the current template.
func (a *App) GetTemplate() *label.Template {
	return a.CurrentTemplate()
}

// CurrentTemplate returns the current template (API service method).
func (a *App) CurrentTemplate() *label.Template {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.template == nil {
		return label.BlankTemplate()
	}
	out := a.template.Clone()
	label.EnsureLayout(out)
	return out
}

// FindTemplate resolves a template by id or name.
func (a *App) FindTemplate(idOrName string) (*label.Template, error) {
	idOrName = strings.TrimSpace(idOrName)
	if idOrName == "" {
		return a.CurrentTemplate(), nil
	}
	current := a.CurrentTemplate()
	if current != nil && (current.ID == idOrName || strings.EqualFold(current.Name, idOrName)) {
		return current, nil
	}
	if a.store != nil {
		if t, err := a.store.FindTemplate(idOrName); err == nil && t != nil {
			label.EnsureLayout(t)
			return t, nil
		}
	}
	if t, _ := a.findTemplateInFolder(idOrName); t != nil {
		return t, nil
	}
	return nil, fmt.Errorf("template %q not found", idOrName)
}

// PrinterProfiles returns all configured printer profiles (API service method).
func (a *App) PrinterProfiles() []print.Profile {
	return a.GetPrinterProfiles()
}

// GetAPIInfo returns the local integration API endpoint and bearer token.
func (a *App) GetAPIInfo() APIInfo {
	a.apiMu.Lock()
	defer a.apiMu.Unlock()
	url := ""
	if a.apiServer != nil {
		url = a.apiServer.URL()
	}
	return APIInfo{
		URL: url, Token: a.apiToken,
		Running: a.apiServer != nil, Enabled: a.apiEnabled,
	}
}

const integrationAPISettingKey = "integration_api_enabled"

// SetAPIEnabled starts or stops the local Integration API and persists the
// preference. The API is disabled by default.
func (a *App) SetAPIEnabled(enabled bool) error {
	if enabled {
		if err := a.startIntegrationAPI(); err != nil {
			return err
		}
		if a.store != nil {
			if err := a.store.SetSetting(integrationAPISettingKey, "1"); err != nil {
				_ = a.stopIntegrationAPI()
				return err
			}
		}
		return nil
	}
	if a.store != nil {
		if err := a.store.SetSetting(integrationAPISettingKey, "0"); err != nil {
			return err
		}
	}
	return a.stopIntegrationAPI()
}

func (a *App) startIntegrationAPI() error {
	a.apiMu.Lock()
	defer a.apiMu.Unlock()
	if a.apiServer != nil {
		a.apiEnabled = true
		return nil
	}
	token := a.apiToken
	if token == "" {
		loaded, err := sldapi.LoadToken()
		if err != nil {
			return err
		}
		token = loaded
		a.apiToken = token
	}
	addr := strings.TrimSpace(os.Getenv("SLD_API_ADDR"))
	if addr == "" {
		addr = "127.0.0.1:7465"
	}
	srv := sldapi.New(a, addr, token)
	if err := srv.Start(); err != nil {
		return err
	}
	a.apiServer = srv
	a.apiEnabled = true
	return nil
}

func (a *App) stopIntegrationAPI() error {
	a.apiMu.Lock()
	srv := a.apiServer
	a.apiServer = nil
	a.apiEnabled = false
	a.apiMu.Unlock()
	if srv == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return srv.Stop(ctx)
}

// ResetTemplate restores the built-in demo label.
func (a *App) ResetTemplate() *label.Template {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.template = label.SampleTemplate()
	a.currentPath = ""
	if a.store != nil {
		if err := a.store.SaveTemplate(a.template); err != nil {
			log.Printf("reset template: %v", err)
		}
	}
	return a.template.Clone()
}

// NewTemplate creates and persists a blank document.
func (a *App) NewTemplate() *label.Template {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.template = label.BlankTemplate()
	a.currentPath = ""
	if a.store != nil {
		if err := a.store.SaveTemplate(a.template); err != nil {
			log.Printf("new template: %v", err)
		}
	}
	return a.template.Clone()
}

// ImageAsset is a picked image encoded as a data URL.
type ImageAsset struct {
	DataURL string `json:"dataUrl"`
	Name    string `json:"name"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
}

// ImportImageFile opens a native image picker and returns an embedded data URL.
func (a *App) ImportImageFile() (*ImageAsset, error) {
	path, err := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Insert image",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Images (*.png, *.jpg, *.jpeg, *.gif, *.svg)", Pattern: "*.png;*.jpg;*.jpeg;*.gif;*.svg"},
		},
	})
	if err != nil || strings.TrimSpace(path) == "" {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) > 25<<20 {
		return nil, fmt.Errorf("image is larger than 25 MB; resize it first")
	}
	mime := http.DetectContentType(data)
	var width, height int
	if strings.EqualFold(filepath.Ext(path), ".svg") || looksLikeSVG(data) {
		data, width, height, err = rasterizeSVG(data)
		if err != nil {
			return nil, err
		}
		mime = "image/png"
	} else {
		switch mime {
		case "image/png", "image/jpeg", "image/gif":
		default:
			return nil, fmt.Errorf("unsupported image type %q", mime)
		}
		data, mime, width, height, err = prepareImage(data, mime)
		if err != nil {
			return nil, err
		}
	}
	asset := &ImageAsset{
		DataURL: "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data),
		Name:    filepath.Base(path),
		Width:   width,
		Height:  height,
	}
	// Image decoding/encoding can allocate large temporary buffers. Return
	// them to the OS promptly instead of letting the Go heap stay inflated.
	data = nil
	debug.FreeOSMemory()
	return asset, nil
}

// ReadPrinterCodeFile opens a native file picker for ZPL/EPL/TSPL source.
func (a *App) ReadPrinterCodeFile() (*PrinterCodeFile, error) {
	path, err := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Import printer code",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Printer code (*.zpl, *.epl, *.tspl, *.txt)", Pattern: "*.zpl;*.epl;*.tspl;*.txt"},
		},
	})
	if err != nil || strings.TrimSpace(path) == "" {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) > 4<<20 {
		return nil, fmt.Errorf("printer code is larger than 4 MB")
	}
	code := string(data)
	return &PrinterCodeFile{
		Code:   code,
		Name:   filepath.Base(path),
		Format: labelcode.Detect(code),
	}, nil
}

// ParsePrinterCode converts ZPL/EPL/TSPL source into a label template.
func (a *App) ParsePrinterCode(code, format string) (*PrinterCodeImport, error) {
	f := strings.ToLower(strings.TrimSpace(format))
	var tpl *label.Template
	var warnings []string
	var err error
	if f == "" || f == "auto" {
		tpl, warnings, f, err = labelcode.ParseBest(code)
	} else {
		tpl, warnings, err = labelcode.Parse(f, code)
		if err == nil && (tpl == nil || len(tpl.Elements) == 0) {
			// A selected format can be wrong for copied samples; try all
			// parsers before declaring failure.
			if bestTpl, bestWarnings, bestFormat, bestErr := labelcode.ParseBest(code); bestErr == nil {
				tpl, warnings, f = bestTpl, bestWarnings, bestFormat
				warnings = append(warnings, "auto-detected "+strings.ToUpper(bestFormat)+" input")
			}
		}
	}
	if err != nil {
		// Last resort: let ParseBest choose a usable parser.
		if bestTpl, bestWarnings, bestFormat, bestErr := labelcode.ParseBest(code); bestErr == nil {
			tpl, warnings, f, err = bestTpl, bestWarnings, bestFormat, nil
		}
	}
	if err != nil {
		return nil, err
	}
	if tpl == nil {
		return nil, fmt.Errorf("could not parse printer code")
	}
	tpl.Name = "Imported " + strings.ToUpper(f)
	if tpl.ID == "" {
		tpl.ID = label.NewTemplateID()
	}
	if tpl.SchemaVersion == 0 {
		tpl.SchemaVersion = 1
	}
	if tpl.Version < 1 {
		tpl.Version = 1
	}
	label.EnsureLayout(tpl)

	a.mu.Lock()
	a.template = tpl.Clone()
	a.currentPath = ""
	a.mu.Unlock()
	if a.store != nil {
		if err := a.store.SaveTemplate(tpl); err != nil {
			log.Printf("store imported code template: %v", err)
		}
	}
	a.SetWindowTitle(tpl.Name)
	return &PrinterCodeImport{
		Template: tpl.Clone(),
		Format:   f,
		Warnings: warnings,
	}, nil
}

// ListFonts returns the embedded font and installed system font families.
func (a *App) ListFonts() []string {
	return render.ListFonts()
}

// DraftInfo is an autosaved, unsaved document.
type DraftInfo struct {
	Template *label.Template `json:"template"`
	SavedAt  string          `json:"savedAt"`
}

type draftFile struct {
	Template *label.Template `json:"template"`
	SavedAt  string          `json:"savedAt"`
}

// SaveDraft atomically writes an autosave copy outside the workspace database.
// It never touches the original .sld file.
func (a *App) SaveDraft(t *label.Template) error {
	if t == nil {
		return fmt.Errorf("template is nil")
	}
	if a.configDir == "" {
		return fmt.Errorf("config directory is unavailable")
	}
	if err := os.MkdirAll(a.configDir, 0o700); err != nil {
		return err
	}
	payload, err := json.Marshal(draftFile{Template: t.Clone(), SavedAt: time.Now().UTC().Format(time.RFC3339)})
	if err != nil {
		return err
	}
	path := filepath.Join(a.configDir, "draft.json")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, payload, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// LoadDraft returns the autosaved document, or nil when there is none.
func (a *App) LoadDraft() (*DraftInfo, error) {
	if a.configDir == "" {
		return nil, nil
	}
	payload, err := os.ReadFile(filepath.Join(a.configDir, "draft.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var draft draftFile
	if err := json.Unmarshal(payload, &draft); err != nil {
		return nil, err
	}
	label.EnsureLayout(draft.Template)
	return &DraftInfo{Template: draft.Template, SavedAt: draft.SavedAt}, nil
}

// ClearDraft removes the autosave copy after a save or explicit discard.
func (a *App) ClearDraft() error {
	if a.configDir == "" {
		return nil
	}
	err := os.Remove(filepath.Join(a.configDir, "draft.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// ValidateTemplate reports missing fields, overflow and invalid barcodes for
// the current record.
func (a *App) ValidateTemplate(t *label.Template, data map[string]any, index int) []sldvalidate.Issue {
	if t == nil {
		t = a.CurrentTemplate()
	}
	if resolved, err := a.resolveCodeData(t, data, index, false); err == nil {
		data = resolved
	}
	issues := sldvalidate.Template(t, data, index)
	if issues == nil {
		return []sldvalidate.Issue{}
	}
	return issues
}

// SaveTemplate persists the template and returns the saved copy.
func (a *App) SaveTemplate(t *label.Template) (*label.Template, error) {
	if t == nil {
		return nil, fmt.Errorf("template is nil")
	}
	next := t.Clone()
	label.EnsureLayout(next)
	label.TouchMetadata(next, time.Now())
	if next.Version < 1 {
		next.Version = 1
	} else {
		next.Version++
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.currentPath != "" {
		if err := writeTemplateFile(a.currentPath, next); err != nil {
			return nil, err
		}
	}
	if a.store != nil {
		if err := a.store.SaveTemplate(next); err != nil {
			return nil, err
		}
	}
	a.template = next
	_ = a.ClearDraft()
	return next.Clone(), nil
}

// SaveTemplateAsResult is returned by SaveTemplateAs.
type SaveTemplateAsResult struct {
	Template *label.Template `json:"template"`
	Path     string          `json:"path"`
}

// SaveTemplateAs writes the current design to a new .sld file and switches the
// document to that file. The template gets a fresh id so the original library
// entry is not overwritten.
func (a *App) SaveTemplateAs(t *label.Template) (*SaveTemplateAsResult, error) {
	if t == nil {
		return nil, fmt.Errorf("template is nil")
	}
	name := strings.TrimSpace(t.Name)
	if name == "" {
		name = "label"
	}
	folder := a.templateFolderPath()
	if folder != "" {
		_ = os.MkdirAll(folder, 0o755)
	}
	path, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:            "Save label template as",
		DefaultFilename:  name + ".sld",
		DefaultDirectory: folder,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Simple Label Designer (*.sld)", Pattern: "*.sld"},
		},
	})
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(path) == "" {
		return nil, nil
	}
	if !strings.EqualFold(filepath.Ext(path), ".sld") {
		path += ".sld"
	}
	next := t.Clone()
	next.ID = label.NewTemplateID()
	next.Name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	next.Version = 1
	label.EnsureLayout(next)
	label.TouchMetadata(next, time.Now())
	if err := writeTemplateFile(path, next); err != nil {
		return nil, err
	}
	a.mu.Lock()
	a.template = next
	a.currentPath = path
	a.mu.Unlock()
	if a.store != nil {
		if err := a.store.SaveTemplate(next); err != nil {
			return nil, err
		}
	}
	a.SetWindowTitle(next.Name)
	_ = a.ClearDraft()
	return &SaveTemplateAsResult{Template: next.Clone(), Path: path}, nil
}

func writeTemplateFile(path string, t *label.Template) error {
	payload, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, payload, 0o644)
}

// PrintBatch prints one label per dataset row.
func (a *App) PrintBatch(t *label.Template, printerID string, address string, copies int, rows []map[string]any) (*print.BatchResult, error) {
	if t == nil {
		a.mu.RLock()
		t = a.template.Clone()
		a.mu.RUnlock()
	}
	if copies < 1 {
		copies = 1
	}
	if copies > 99 {
		copies = 99
	}
	profile, ok := a.profileFor(printerID)
	if !ok {
		return nil, fmt.Errorf("unknown printer %q", printerID)
	}
	if address = strings.TrimSpace(address); address != "" {
		profile.Address = normalizePrinterAddress(address)
	}
	resolvedRows := make([]map[string]any, len(rows))
	for i, row := range rows {
		resolved, err := a.resolveCodeData(t, row, i, true)
		if err != nil {
			return nil, err
		}
		resolvedRows[i] = resolved
	}
	rows = resolvedRows
	a.printCancel.Store(false)
	result, err := print.SendBatchWithCancel(t, profile, copies, rows, func() bool {
		return a.printCancel.Load()
	})
	if result != nil {
		layout := t.Layout.Normalized(t.Size)
		printed := len(rows)
		if result.Cancelled {
			if layout.Multi(t.Size) {
				printed = min(len(rows), result.Jobs*layout.Cells())
			} else {
				printed = result.Jobs
			}
		}
		if printed > len(rows) {
			printed = len(rows)
		}
		for i := 0; i < printed; i++ {
			a.recordPrint(t, rows[i], profile.ID, copies, "batch", i)
		}
		a.appendBatchLog(t, profile, copies, len(rows), result, err)
	}
	return result, err
}

type batchLogEntry struct {
	Time      string   `json:"time"`
	Template  string   `json:"template"`
	Version   int      `json:"version"`
	Printer   string   `json:"printer"`
	Address   string   `json:"address"`
	Protocol  string   `json:"protocol"`
	Copies    int      `json:"copies"`
	Rows      int      `json:"rows"`
	Jobs      int      `json:"jobs"`
	Bytes     int      `json:"bytes"`
	Cancelled bool     `json:"cancelled,omitempty"`
	Errors    []string `json:"errors,omitempty"`
}

func (a *App) appendBatchLog(t *label.Template, profile print.Profile, copies, rows int, result *print.BatchResult, runErr error) {
	if a == nil || strings.TrimSpace(a.configDir) == "" || t == nil || result == nil {
		return
	}
	entry := batchLogEntry{
		Time: time.Now().UTC().Format(time.RFC3339), Template: t.Name, Version: t.Version,
		Printer: profile.ID, Address: profile.Address, Protocol: profile.Protocol,
		Copies: copies, Rows: rows, Jobs: result.Jobs, Bytes: result.Bytes,
		Cancelled: result.Cancelled, Errors: result.Errors,
	}
	if runErr != nil {
		entry.Errors = append(entry.Errors, runErr.Error())
	}
	path := filepath.Join(a.configDir, "print-batches.log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_ = json.NewEncoder(f).Encode(entry)
}

// PrintBatchWithKey prints a batch with an optional idempotency key.
func (a *App) PrintBatchWithKey(t *label.Template, printerID, address string, copies int, rows []map[string]any, key string) (*print.BatchResult, error) {
	if strings.TrimSpace(key) == "" || a.store == nil {
		return a.PrintBatch(t, printerID, address, copies, rows)
	}
	if t == nil {
		a.mu.RLock()
		t = a.template.Clone()
		a.mu.RUnlock()
	}
	job, duplicate, err := a.store.BeginPrintJob(key, "api", t.Name, printerID)
	if err != nil {
		return nil, err
	}
	if duplicate {
		return &print.BatchResult{Bytes: job.Bytes, JobID: job.ID, Duplicate: true}, nil
	}
	res, printErr := a.PrintBatch(t, printerID, address, copies, rows)
	status := "sent"
	errText := ""
	if printErr != nil {
		status = "failed"
		errText = printErr.Error()
	}
	bytes := 0
	if res != nil {
		bytes = res.Bytes
		res.JobID = job.ID
	}
	_ = a.store.FinishPrintJob(job.ID, status, bytes, errText)
	return res, printErr
}

// RenderPagePreview renders the full media page with layout guides.
func (a *App) RenderPagePreview(t *label.Template, data map[string]any) (*PagePreview, error) {
	return a.RenderPagePreviewAt(t, data, 0)
}

// RenderPagePreviewAt is RenderPagePreview with the record index used by
// {{serial}}.
func (a *App) RenderPagePreviewAt(t *label.Template, data map[string]any, index int) (*PagePreview, error) {
	if t == nil {
		a.mu.RLock()
		t = a.template.Clone()
		a.mu.RUnlock()
	}
	if resolved, err := a.resolveCodeData(t, data, index, false); err == nil {
		data = resolved
	}
	res, err := render.RenderPagePNG(t, render.PageOptions{
		DPI:        t.DPI,
		Data:       []map[string]any{data},
		Repeat:     true,
		Guides:     true,
		StartIndex: index,
	})
	if err != nil {
		return nil, err
	}
	return &PagePreview{
		DataURL:       "data:image/png;base64," + base64.StdEncoding.EncodeToString(res.PNG),
		WidthPx:       res.WidthPx,
		HeightPx:      res.HeightPx,
		DPI:           res.DPI,
		MediaWidthMM:  res.MediaWidthMM,
		MediaHeightMM: res.MediaHeightMM,
		Columns:       res.Columns,
		Rows:          res.Rows,
	}, nil
}

// printFingerprint hashes the resolved visual content of a label.
func printFingerprint(t *label.Template) (string, error) {
	if t == nil {
		return "", fmt.Errorf("template is nil")
	}
	payload := struct {
		ID       string          `json:"id"`
		Size     label.Size      `json:"size"`
		DPI      int             `json:"dpi"`
		Layout   *label.Layout   `json:"layout,omitempty"`
		Elements []label.Element `json:"elements"`
	}{
		ID:       t.ID,
		Size:     t.Size,
		DPI:      t.DPI,
		Layout:   t.Layout,
		Elements: t.Elements,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// CheckPrint reports whether the current record was already printed.
func (a *App) CheckPrint(t *label.Template, data map[string]any) (*PrintCheck, error) {
	return a.CheckPrintAt(t, data, 0)
}

// CheckPrintAt is CheckPrint with the record index used by {{serial}}.
func (a *App) CheckPrintAt(t *label.Template, data map[string]any, index int) (*PrintCheck, error) {
	if t == nil {
		t = a.CurrentTemplate()
	}
	if codeData, err := a.resolveCodeData(t, data, index, false); err == nil {
		data = codeData
	}
	resolved := label.ResolveDataAt(t, data, label.ResolveOptions{Index: index})
	fingerprint, err := printFingerprint(resolved)
	if err != nil {
		return nil, err
	}
	check := &PrintCheck{}
	if a.store == nil {
		return check, nil
	}
	record, err := a.store.LatestPrint(fingerprint)
	if err != nil {
		return nil, err
	}
	if record != nil {
		check.Duplicate = true
		check.LastPrintedAt = record.PrintedAt
		check.LastPrinter = record.PrinterID
	}
	return check, nil
}

// CheckPrintBatch reports duplicate rows and rows already present in history.
func (a *App) CheckPrintBatch(t *label.Template, rows []map[string]any) (*BatchPrintCheck, error) {
	if t == nil {
		t = a.CurrentTemplate()
	}
	out := &BatchPrintCheck{Total: len(rows)}
	seen := map[string]int{}
	for i, row := range rows {
		if codeData, err := a.resolveCodeData(t, row, i, false); err == nil {
			row = codeData
		}
		resolved := label.ResolveDataAt(t, row, label.ResolveOptions{Index: i})
		fingerprint, err := printFingerprint(resolved)
		if err != nil {
			return nil, err
		}
		if _, ok := seen[fingerprint]; ok {
			out.DuplicateCount++
			out.DuplicateRows = append(out.DuplicateRows, i)
		} else {
			seen[fingerprint] = i
		}
		if a.store != nil {
			record, err := a.store.LatestPrint(fingerprint)
			if err != nil {
				return nil, err
			}
			if record != nil {
				out.PrintedCount++
				out.PrintedRows = append(out.PrintedRows, i)
			}
		}
	}
	return out, nil
}

// CancelPrint asks a running batch to stop after the current label. A label
// already sent to a raw printer/queue cannot be recalled.
func (a *App) CancelPrint() {
	a.printCancel.Store(true)
}

// GetPrintHistory returns recent successful prints.
func (a *App) GetPrintHistory() ([]store.PrintRecord, error) {
	if a.store == nil {
		return []store.PrintRecord{}, nil
	}
	return a.store.RecentPrints(30)
}

// ClearPrintHistory removes the local print history.
func (a *App) ClearPrintHistory() error {
	if a.store == nil {
		return nil
	}
	return a.store.ClearPrintHistory()
}

// resolveCodeData injects the generated {{code}} value for one record.
// commit=false peeks at the next sequence for preview/export; commit=true
// consumes it for an actual print.
func (a *App) resolveCodeData(t *label.Template, data map[string]any, index int, commit bool) (map[string]any, error) {
	if t == nil || t.Code == nil || strings.TrimSpace(t.Code.Pattern) == "" {
		return data, nil
	}
	now := time.Now()
	key := label.CodeSequenceKey(*t.Code, t.ID, data, now)
	start, step := t.Code.Start, t.Code.Step
	if start == 0 {
		start = 1
	}
	if step == 0 {
		step = 1
	}
	seq := start + index*step
	if a.store != nil {
		var err error
		if commit {
			seq, err = a.store.NextSequence(key, start, step)
		} else {
			seq, err = a.store.PeekSequence(key, start, step, index)
		}
		if err != nil {
			return nil, err
		}
	}
	out := map[string]any{}
	for k, v := range data {
		out[k] = v
	}
	out["code"] = label.ResolveCode(*t.Code, data, seq, now)
	return out, nil
}

func (a *App) recordPrint(t *label.Template, data map[string]any, printerID string, copies int, source string, index int) {
	if a.store == nil || t == nil {
		return
	}
	resolved := label.ResolveDataAt(t, data, label.ResolveOptions{Index: index})
	fingerprint, err := printFingerprint(resolved)
	if err != nil {
		return
	}
	_ = a.store.RecordPrint(store.PrintRecord{
		TemplateID:   resolved.ID,
		TemplateName: resolved.Name,
		Fingerprint:  fingerprint,
		PrinterID:    printerID,
		Copies:       copies,
		Source:       source,
	})
}

// GetPrinterProfiles returns built-in targets and user-created profiles.
func (a *App) GetPrinterProfiles() []print.Profile {
	profiles := print.DefaultProfiles()
	if a.store == nil {
		return profiles
	}
	overrides, err := a.store.ListPrinterSettings()
	if err != nil {
		return profiles
	}
	for i := range profiles {
		profiles[i].BuiltIn = true
		if o, ok := overrides[profiles[i].ID]; ok {
			applyPrinterSettings(&profiles[i], o)
		}
	}
	custom := make([]print.Profile, 0)
	for id, o := range overrides {
		if _, ok := print.FindProfile(id); ok {
			continue
		}
		custom = append(custom, profileFromSettings(o))
	}
	sort.Slice(custom, func(i, j int) bool {
		return strings.ToLower(custom[i].Name) < strings.ToLower(custom[j].Name)
	})
	return append(profiles, custom...)
}

func profileFromSettings(o store.PrinterSettings) print.Profile {
	p := print.Profile{
		ID: o.ProfileID, Name: o.Name, Protocol: o.Protocol, Mode: o.Mode,
		Address: o.Address, DPI: o.DPI, WidthMM: o.WidthMM, HeightMM: o.HeightMM,
		Darkness: o.Darkness, Speed: o.Speed, OffsetXMM: o.OffsetXMM,
		OffsetYMM: o.OffsetYMM, GapMM: o.GapMM, MediaType: o.MediaType,
	}
	if p.Protocol == "" {
		p.Protocol = "zpl"
	}
	if p.Mode == "" {
		p.Mode = "native"
	}
	if p.DPI == 0 {
		p.DPI = 203
	}
	if p.WidthMM == 0 {
		p.WidthMM = 100
	}
	if p.HeightMM == 0 {
		p.HeightMM = 150
	}
	if p.Darkness == 0 {
		p.Darkness = 15
	}
	if p.Speed == 0 {
		p.Speed = 4
	}
	if p.Address == "" {
		p.Address = "127.0.0.1:9100"
	}
	if p.MediaType == "" {
		p.MediaType = "gap"
	}
	if p.MediaType != "continuous" && p.GapMM == 0 {
		p.GapMM = 2
	}
	if p.Name == "" {
		p.Name = p.ID
	}
	return p
}

func applyPrinterSettings(p *print.Profile, o store.PrinterSettings) {
	if o.Name != "" {
		p.Name = o.Name
	}
	if o.Address != "" {
		p.Address = o.Address
	}
	if o.WidthMM > 0 {
		p.WidthMM = o.WidthMM
	}
	if o.HeightMM > 0 {
		p.HeightMM = o.HeightMM
	}
	if o.DPI > 0 {
		p.DPI = o.DPI
	}
	if o.Darkness > 0 {
		p.Darkness = o.Darkness
	}
	if o.Speed > 0 {
		p.Speed = o.Speed
	}
	if o.Mode != "" {
		p.Mode = o.Mode
	}
	if o.Protocol != "" {
		p.Protocol = o.Protocol
	}
	p.OffsetXMM = o.OffsetXMM
	p.OffsetYMM = o.OffsetYMM
	if o.MediaType != "" {
		p.MediaType = o.MediaType
	}
	if p.MediaType == "continuous" {
		p.GapMM = 0
	} else if o.GapMM > 0 {
		p.GapMM = o.GapMM
	}
}

// profileFor resolves a built-in or user-created printer.
func (a *App) profileFor(id string) (print.Profile, bool) {
	if p, ok := print.FindProfile(id); ok {
		p.BuiltIn = true
		if a.store != nil {
			overrides, err := a.store.ListPrinterSettings()
			if err == nil {
				if o, ok := overrides[id]; ok {
					applyPrinterSettings(&p, o)
				}
			}
		}
		return p, true
	}
	if a.store != nil {
		overrides, err := a.store.ListPrinterSettings()
		if err == nil {
			if o, ok := overrides[id]; ok {
				p := profileFromSettings(o)
				p.BuiltIn = false
				return p, true
			}
		}
	}
	return print.Profile{}, false
}

// SavePrinterProfile creates or updates a printer profile.
func (a *App) SavePrinterProfile(p print.Profile) (print.Profile, error) {
	id := strings.TrimSpace(p.ID)
	def, builtIn := print.FindProfile(id)
	base := def
	if !builtIn {
		base = print.Profile{
			ID: id, Name: p.Name, Protocol: "zpl", Mode: "native",
			Address: "127.0.0.1:9100", DPI: 203, WidthMM: 100, HeightMM: 150,
			Darkness: 15, Speed: 4, GapMM: 2, MediaType: "gap",
		}
		if a.store != nil {
			overrides, err := a.store.ListPrinterSettings()
			if err == nil {
				if o, ok := overrides[id]; ok {
					base = profileFromSettings(o)
				}
			}
		}
	}
	if id == "" {
		id = fmt.Sprintf("prn_%d", time.Now().UnixNano())
	}
	p.ID = id
	if p.Protocol == "" {
		p.Protocol = base.Protocol
	}
	if p.Protocol != "zpl" && p.Protocol != "tspl" {
		return print.Profile{}, fmt.Errorf("protocol must be zpl or tspl")
	}
	if p.Mode == "" {
		p.Mode = base.Mode
	}
	if p.Mode != "native" && p.Mode != "raster" {
		return print.Profile{}, fmt.Errorf("mode must be native or raster")
	}
	if p.DPI == 0 {
		p.DPI = base.DPI
	}
	if p.Darkness == 0 {
		p.Darkness = base.Darkness
	}
	if p.Speed == 0 {
		p.Speed = base.Speed
	}
	if p.DPI != 203 && p.DPI != 300 && p.DPI != 600 {
		return print.Profile{}, fmt.Errorf("dpi must be 203, 300 or 600")
	}
	if p.Darkness < 1 || p.Darkness > 30 {
		return print.Profile{}, fmt.Errorf("darkness must be 1..30")
	}
	if p.Speed < 1 || p.Speed > 14 {
		return print.Profile{}, fmt.Errorf("speed must be 1..14")
	}
	if p.OffsetXMM < -20 || p.OffsetXMM > 20 || p.OffsetYMM < -20 || p.OffsetYMM > 20 {
		return print.Profile{}, fmt.Errorf("calibration offset must be between -20 and 20 mm")
	}
	if p.GapMM < 0 || p.GapMM > 20 {
		return print.Profile{}, fmt.Errorf("gap must be between 0 and 20 mm")
	}
	switch p.MediaType {
	case "":
		p.MediaType = base.MediaType
	case "gap", "blackmark", "continuous":
	default:
		return print.Profile{}, fmt.Errorf("media type must be gap, blackmark or continuous")
	}
	if p.MediaType == "" {
		p.MediaType = "gap"
	}
	if p.MediaType == "continuous" {
		p.GapMM = 0
	} else if p.GapMM == 0 {
		p.GapMM = 2
	}
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		if builtIn {
			p.Name = base.Name
		} else {
			p.Name = "Printer"
		}
	}
	if p.WidthMM <= 0 {
		p.WidthMM = base.WidthMM
	}
	if p.HeightMM <= 0 {
		p.HeightMM = base.HeightMM
	}
	if p.WidthMM < 10 || p.HeightMM < 10 {
		return print.Profile{}, fmt.Errorf("paper size must be at least 10 mm")
	}
	p.Address = normalizePrinterAddress(p.Address)
	if p.Address == "" {
		p.Address = base.Address
	}
	p.BuiltIn = builtIn
	if a.store != nil {
		if err := a.store.SavePrinterSettings(store.PrinterSettings{
			ProfileID: p.ID,
			Name:      p.Name,
			Address:   p.Address,
			DPI:       p.DPI,
			Darkness:  p.Darkness,
			Speed:     p.Speed,
			Mode:      p.Mode,
			Protocol:  p.Protocol,
			WidthMM:   p.WidthMM,
			HeightMM:  p.HeightMM,
			OffsetXMM: p.OffsetXMM,
			OffsetYMM: p.OffsetYMM,
			GapMM:     p.GapMM,
			MediaType: p.MediaType,
		}); err != nil {
			return print.Profile{}, err
		}
	}
	merged, _ := a.profileFor(p.ID)
	return merged, nil
}

// ResetPrinterProfile removes saved overrides for a built-in printer.
func (a *App) ResetPrinterProfile(id string) (print.Profile, error) {
	def, ok := print.FindProfile(id)
	if !ok {
		return print.Profile{}, fmt.Errorf("unknown built-in printer %q", id)
	}
	if a.store != nil {
		if err := a.store.DeletePrinterSettings(id); err != nil {
			return print.Profile{}, err
		}
	}
	def.BuiltIn = true
	return def, nil
}

// DeletePrinterProfile removes a user-created printer.
func (a *App) DeletePrinterProfile(id string) error {
	if _, ok := print.FindProfile(id); ok {
		return fmt.Errorf("built-in printer cannot be deleted; reset it instead")
	}
	if a.store == nil {
		return fmt.Errorf("workspace store is unavailable")
	}
	if err := a.store.DeletePrinterSettings(id); err != nil {
		return err
	}
	if a.GetDefaultPrinter() == id {
		_ = a.store.SetSetting("default_printer", "")
	}
	return nil
}

// normalizePrinterAddress adds the default raw-print port when missing.
func normalizePrinterAddress(address string) string {
	address = strings.TrimSpace(address)
	if address == "" {
		return ""
	}
	for _, prefix := range []string{"spool:", "usb:", "file:", "tcp://"} {
		if strings.HasPrefix(address, prefix) {
			return address
		}
	}
	if strings.HasPrefix(address, "/dev/") {
		return address
	}
	if _, _, err := net.SplitHostPort(address); err != nil {
		address += ":9100"
	}
	return address
}

// TestPrinterConnection opens a TCP connection to the printer address.
func (a *App) TestPrinterConnection(address string) error {
	address = normalizePrinterAddress(address)
	if address == "" {
		return fmt.Errorf("address is required")
	}
	return print.CheckAddress(address)
}

// GetDefaultPrinter returns the saved default printer id, if any.
func (a *App) GetDefaultPrinter() string {
	if a.store == nil {
		return ""
	}
	value, err := a.store.GetSetting("default_printer")
	if err != nil {
		return ""
	}
	return value
}

// SetDefaultPrinter stores the default printer id.
func (a *App) SetDefaultPrinter(id string) error {
	if _, ok := a.profileFor(id); !ok {
		return fmt.Errorf("unknown printer %q", id)
	}
	if a.store == nil {
		return nil
	}
	return a.store.SetSetting("default_printer", id)
}

// OpenConfigFolder opens the SLD config directory in the OS file manager.
func (a *App) OpenConfigFolder() error {
	dir := a.configDir
	if dir == "" {
		d, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(d, "SLD")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	return cmd.Start()
}

// ImportDataFile opens a native file picker and imports CSV/TSV/JSON/XLSX/XLSM.
func (a *App) ImportDataFile() (*dataset.Table, error) {
	path, err := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Import label data",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Data files (*.csv, *.tsv, *.json, *.xlsx, *.xlsm)", Pattern: "*.csv;*.tsv;*.json;*.xlsx;*.xlsm"},
		},
	})
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, nil
	}
	return dataset.LoadFile(path)
}

// QuerySQLite loads a read-only query from a local SQLite database.
func (a *App) QuerySQLite(path, query string) (*dataset.Table, error) {
	return dataset.QuerySQLite(a.ctx, path, query)
}

// PickSQLiteFile opens a native picker for a local SQLite database.
func (a *App) PickSQLiteFile() (string, error) {
	path, err := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Open SQLite database",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "SQLite (*.db, *.sqlite, *.sqlite3)", Pattern: "*.db;*.sqlite;*.sqlite3"},
		},
	})
	if err != nil {
		return "", err
	}
	return path, nil
}

// QuerySQLServer loads a read-only SQL Server query result.
func (a *App) QuerySQLServer(server, database, user, password, query string, encrypt bool) (*dataset.Table, error) {
	return dataset.QuerySQLServer(a.ctx, server, database, user, password, query, encrypt)
}

// GetDataSources returns saved connection metadata (never passwords).
func (a *App) GetDataSources() ([]store.DataSource, error) {
	if a.store == nil {
		return nil, fmt.Errorf("workspace store is unavailable")
	}
	return a.store.ListDataSources()
}

// SaveSQLServerSource saves connection metadata and an encrypted password.
// A blank password preserves the previously saved password for that id.
func (a *App) SaveSQLServerSource(id, name, server, database, user, password, query string, encrypt bool) (*store.DataSource, error) {
	if a.store == nil {
		return nil, fmt.Errorf("workspace store is unavailable")
	}
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("connection name is required")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		id = fmt.Sprintf("ds_%d", time.Now().UnixNano())
	}
	ds := store.DataSource{
		ID:       id,
		Name:     strings.TrimSpace(name),
		Kind:     "sqlserver",
		Server:   strings.TrimSpace(server),
		Database: strings.TrimSpace(database),
		Username: strings.TrimSpace(user),
		Query:    strings.TrimSpace(query),
		Encrypt:  encrypt,
	}
	if existing, err := a.store.GetDataSource(id); err == nil {
		ds.PasswordEnc = existing.PasswordEnc
	}
	if password != "" {
		if a.vault == nil {
			return nil, fmt.Errorf("secret vault is unavailable; password was not saved")
		}
		enc, err := a.vault.Encrypt(password)
		if err != nil {
			return nil, err
		}
		ds.PasswordEnc = enc
	}
	ds.HasPassword = ds.PasswordEnc != ""
	if err := a.store.SaveDataSource(ds); err != nil {
		return nil, err
	}
	return &ds, nil
}

// QuerySavedSQLServer runs a query using a saved connection and its encrypted
// password.
func (a *App) QuerySavedSQLServer(id, query string) (*dataset.Table, error) {
	if a.store == nil || a.vault == nil {
		return nil, fmt.Errorf("saved connections are unavailable")
	}
	ds, err := a.store.GetDataSource(id)
	if err != nil {
		return nil, err
	}
	if ds.PasswordEnc == "" {
		return nil, fmt.Errorf("connection %q has no saved password", ds.Name)
	}
	password, err := a.vault.Decrypt(ds.PasswordEnc)
	if err != nil {
		return nil, fmt.Errorf("decrypt password: %w", err)
	}
	if strings.TrimSpace(query) == "" {
		query = ds.Query
	}
	return dataset.QuerySQLServer(a.ctx, ds.Server, ds.Database, ds.Username, password, query, ds.Encrypt)
}

// DeleteDataSource removes a saved connection.
func (a *App) DeleteDataSource(id string) error {
	if a.store == nil {
		return fmt.Errorf("workspace store is unavailable")
	}
	return a.store.DeleteDataSource(id)
}

// PrintTemplate renders and sends a raw job to the selected printer.
func (a *App) PrintTemplate(t *label.Template, printerID string, address string, copies int, data map[string]any) (*print.Result, error) {
	return a.PrintTemplateAt(t, printerID, address, copies, data, 0)
}

// PrintTemplateAt is PrintTemplate with the record index used by {{serial}}.
func (a *App) PrintTemplateAt(t *label.Template, printerID string, address string, copies int, data map[string]any, index int) (*print.Result, error) {
	if copies < 1 {
		copies = 1
	}
	if copies > 99 {
		copies = 99
	}
	if t == nil {
		a.mu.RLock()
		t = a.template.Clone()
		a.mu.RUnlock()
	}
	if resolved, err := a.resolveCodeData(t, data, index, true); err != nil {
		return nil, err
	} else {
		data = resolved
	}
	t = label.ResolveDataAt(t, data, label.ResolveOptions{Index: index})
	profile, ok := a.profileFor(printerID)
	if !ok {
		return nil, fmt.Errorf("unknown printer %q", printerID)
	}
	if address = strings.TrimSpace(address); address != "" {
		profile.Address = normalizePrinterAddress(address)
	}
	payload, err := print.Render(t, profile, copies)
	if err != nil {
		return nil, err
	}
	if err := print.Send(profile.Address, payload); err != nil {
		return nil, err
	}
	a.recordPrint(t, data, profile.ID, copies, "print", index)
	return &print.Result{
		PrinterID: profile.ID,
		Protocol:  profile.Protocol,
		Address:   profile.Address,
		Bytes:     len(payload),
		Copies:    copies,
	}, nil
}

// PrintTemplateWithKey prints one record with an optional idempotency key.
func (a *App) PrintTemplateWithKey(t *label.Template, printerID, address string, copies int, data map[string]any, key string) (*print.Result, error) {
	if strings.TrimSpace(key) == "" || a.store == nil {
		return a.PrintTemplateAt(t, printerID, address, copies, data, 0)
	}
	if t == nil {
		a.mu.RLock()
		t = a.template.Clone()
		a.mu.RUnlock()
	}
	job, duplicate, err := a.store.BeginPrintJob(key, "api", t.Name, printerID)
	if err != nil {
		return nil, err
	}
	if duplicate {
		return &print.Result{
			PrinterID: job.PrinterID, Bytes: job.Bytes, JobID: job.ID, Duplicate: true,
		}, nil
	}
	res, printErr := a.PrintTemplateAt(t, printerID, address, copies, data, 0)
	status := "sent"
	errText := ""
	if printErr != nil {
		status = "failed"
		errText = printErr.Error()
	}
	bytes := 0
	if res != nil {
		bytes = res.Bytes
		res.JobID = job.ID
	}
	_ = a.store.FinishPrintJob(job.ID, status, bytes, errText)
	return res, printErr
}

// RenderPreview renders a template to a data URL for the designer canvas.
func (a *App) RenderPreview(t *label.Template, data map[string]any) (*Preview, error) {
	return a.RenderPreviewAt(t, data, 0)
}

// RenderPreviewAt is RenderPreview with the record index used by {{serial}}.
func (a *App) RenderPreviewAt(t *label.Template, data map[string]any, index int) (*Preview, error) {
	if t == nil {
		a.mu.RLock()
		t = a.template.Clone()
		a.mu.RUnlock()
	}
	if codeData, err := a.resolveCodeData(t, data, index, false); err == nil {
		data = codeData
	}
	t = label.ResolveDataAt(t, data, label.ResolveOptions{Index: index})
	// The canvas is displayed scaled; capping preview DPI keeps editing snappy
	// while print/export still use the template's full resolution.
	dpi := t.DPI
	if dpi > 150 {
		dpi = 150
	}
	start := time.Now()
	res, err := render.RenderPNG(t, render.Options{DPI: dpi, Transparent: true})
	if err != nil {
		return nil, err
	}
	return &Preview{
		DataURL:  "data:image/png;base64," + base64.StdEncoding.EncodeToString(res.PNG),
		WidthPx:  res.WidthPx,
		HeightPx: res.HeightPx,
		DPI:      res.DPI,
		RenderMS: time.Since(start).Milliseconds(),
	}, nil
}
