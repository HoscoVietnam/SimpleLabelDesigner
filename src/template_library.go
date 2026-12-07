package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/withcoresystem/sld/internal/shared"
	"github.com/withcoresystem/sld/pkg/label"
	"github.com/withcoresystem/sld/pkg/render"
)

const templateFolderSettingKey = "template_folder"

// TemplateLibraryItem is one .sld file in the configured template folder.
type TemplateLibraryItem struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Path      string  `json:"path"`
	Modified  string  `json:"modified"`
	Size      int64   `json:"size"`
	WidthMM   float64 `json:"widthMm"`
	HeightMM  float64 `json:"heightMm"`
	DPI       int     `json:"dpi"`
	Thumbnail string  `json:"thumbnail,omitempty"`
	Error     string  `json:"error,omitempty"`
}

// GetTemplateFolder returns the configured template folder, or the default.
func (a *App) GetTemplateFolder() string {
	return a.templateFolderPath()
}

// SetTemplateFolder persists the template folder and ensures it exists.
func (a *App) SetTemplateFolder(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		path = a.defaultTemplateFolder()
	}
	if err := os.MkdirAll(path, 0o755); err != nil {
		return "", err
	}
	if a.store != nil {
		if err := a.store.SetSetting(templateFolderSettingKey, path); err != nil {
			return "", err
		}
	}
	// Publish the folder to the machine-wide shared settings so the Windows
	// service uses the same template library. This is best-effort: a per-user
	// installation cannot write ProgramData.
	_ = shared.Save(shared.Settings{TemplateFolder: path})
	return path, nil
}

// BrowseTemplateFolder asks the user for a template folder.
func (a *App) BrowseTemplateFolder() (string, error) {
	path, err := wailsruntime.OpenDirectoryDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Choose template folder",
	})
	if err != nil || strings.TrimSpace(path) == "" {
		return "", err
	}
	return a.SetTemplateFolder(path)
}

func (a *App) defaultTemplateFolder() string {
	// The machine installer creates the shared folder and grants users write
	// access. Only adopt it when it already exists so a per-user install (and
	// unit tests) keep using the per-user folder.
	if folder := shared.DefaultTemplateFolder(); folder != "" {
		if info, err := os.Stat(folder); err == nil && info.IsDir() {
			return folder
		}
	}
	dir := a.configDir
	if strings.TrimSpace(dir) == "" {
		if user, err := os.UserConfigDir(); err == nil {
			dir = filepath.Join(user, "SLD")
		}
	}
	if strings.TrimSpace(dir) == "" {
		return ""
	}
	return filepath.Join(dir, "templates")
}

func (a *App) templateFolderPath() string {
	if s, err := shared.Load(); err == nil && strings.TrimSpace(s.TemplateFolder) != "" {
		return s.TemplateFolder
	}
	if a != nil && a.store != nil {
		if value, err := a.store.GetSetting(templateFolderSettingKey); err == nil && strings.TrimSpace(value) != "" {
			return value
		}
	}
	return a.defaultTemplateFolder()
}

// ListTemplateLibrary scans the template folder, renders cached thumbnails and
// returns the files sorted by name.
func (a *App) ListTemplateLibrary() ([]TemplateLibraryItem, error) {
	folder := a.templateFolderPath()
	if folder == "" {
		return []TemplateLibraryItem{}, nil
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	items := make([]TemplateLibraryItem, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".sld") {
			continue
		}
		path := filepath.Join(folder, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}
		tpl, err := readTemplateFile(path)
		item := TemplateLibraryItem{
			Path: path, Name: strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())),
			Modified: info.ModTime().UTC().Format("2006-01-02 15:04"), Size: info.Size(),
		}
		if err != nil {
			item.Error = err.Error()
			items = append(items, item)
			continue
		}
		item.ID = tpl.ID
		item.Name = tpl.Name
		item.WidthMM = tpl.Size.WidthMM
		item.HeightMM = tpl.Size.HeightMM
		item.DPI = tpl.DPI
		item.Thumbnail = a.thumbnailDataURL(path, info, tpl)
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})
	return items, nil
}

func (a *App) thumbnailDataURL(path string, info os.FileInfo, tpl *label.Template) string {
	cacheDir := filepath.Join(a.configDir, "template-thumbs")
	if strings.TrimSpace(a.configDir) == "" {
		return ""
	}
	key := fmt.Sprintf("%s|%d|%d", path, info.Size(), info.ModTime().UnixNano())
	sum := sha256.Sum256([]byte(key))
	cachePath := filepath.Join(cacheDir, hex.EncodeToString(sum[:])+".png")
	if data, err := os.ReadFile(cachePath); err == nil {
		return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return ""
	}
	res, err := render.RenderPNG(tpl, render.Options{DPI: 96})
	if err != nil {
		return ""
	}
	_ = os.WriteFile(cachePath, res.PNG, 0o644)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(res.PNG)
}

func (a *App) findTemplateInFolder(idOrName string) (*label.Template, error) {
	folder := a.templateFolderPath()
	if folder == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, nil
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".sld") {
			continue
		}
		tpl, err := readTemplateFile(filepath.Join(folder, entry.Name()))
		if err != nil {
			continue
		}
		if tpl.ID == idOrName || strings.EqualFold(tpl.Name, idOrName) {
			return tpl, nil
		}
	}
	return nil, nil
}

func readTemplateFile(path string) (*label.Template, error) {
	return label.LoadFile(path)
}
