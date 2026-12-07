// Command sld-cli prints labels without the GUI. It shares the same template,
// dataset, render and print packages as SLD Desktop.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/withcoresystem/sld/internal/branding"
	"github.com/withcoresystem/sld/internal/shared"
	"github.com/withcoresystem/sld/internal/store"
	"github.com/withcoresystem/sld/pkg/dataset"
	sldexport "github.com/withcoresystem/sld/pkg/export"
	"github.com/withcoresystem/sld/pkg/label"
	"github.com/withcoresystem/sld/pkg/print"
	"github.com/withcoresystem/sld/pkg/validate"
)

const version = branding.Version

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "print":
		err = cmdPrint(os.Args[2:])
	case "export":
		err = cmdExport(os.Args[2:])
	case "validate":
		err = cmdValidate(os.Args[2:])
	case "printers":
		err = cmdPrinters(os.Args[2:])
	case "templates":
		err = cmdTemplates(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Println(version)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `sld-cli %s — headless label printing

Usage:
  sld-cli print    --template <file.sld> --data <csv|xlsx|json> [options]
  sld-cli print    --template-id <name-or-id> --data <file> [options]
  sld-cli export   --template <file.sld> --data <file> --format svg|pdf|png|jpeg --output <file> [--all]
  sld-cli validate --template <file.sld> --data <file>
  sld-cli printers [--json]
  sld-cli templates [--json]
  sld-cli version

Print options:
  --printer <id>       zebra-zpl-203 (default), xprinter-tspl-203, zebra-zpl-203-raster
  --address <addr>     override printer address, e.g. 192.168.1.50:9100 or file:/tmp/job.zpl
  --copies <n>         copies per record, 1..99 (default 1)
  --all                print every data record
  --index <n>          1-based record index for a single print (default 1)
  --mode <mode>        native or raster override
  --dpi <dpi>          203, 300 or 600 override
  --dry-run            render but do not send
  --json               JSON output
  --log <file>         append JSON-lines print log
  --idempotency-key    return an existing job instead of printing again
  --store <file>       override workspace database path
`, version)
}

type printOptions struct {
	templatePath string
	templateID   string
	dataPath     string
	printerID    string
	address      string
	copies       int
	all          bool
	index        int
	mode         string
	dpi          int
	dryRun       bool
	jsonOut      bool
	logPath      string
	storePath    string
	idempotency  string
}

type printSummary struct {
	OK        bool     `json:"ok"`
	JobID     string   `json:"jobId,omitempty"`
	Duplicate bool     `json:"duplicate,omitempty"`
	Template  string   `json:"template"`
	Data      string   `json:"data,omitempty"`
	Printer   string   `json:"printer"`
	Address   string   `json:"address"`
	Protocol  string   `json:"protocol"`
	Rows      int      `json:"rows"`
	Copies    int      `json:"copies"`
	Bytes     int      `json:"bytes"`
	DryRun    bool     `json:"dryRun"`
	Errors    []string `json:"errors,omitempty"`
}

type logEntry struct {
	Time     string `json:"time"`
	Command  string `json:"command"`
	JobID    string `json:"jobId,omitempty"`
	Template string `json:"template,omitempty"`
	Data     string `json:"data,omitempty"`
	Printer  string `json:"printer,omitempty"`
	Address  string `json:"address,omitempty"`
	Protocol string `json:"protocol,omitempty"`
	Rows     int    `json:"rows,omitempty"`
	Copies   int    `json:"copies,omitempty"`
	Bytes    int    `json:"bytes,omitempty"`
	DryRun   bool   `json:"dryRun,omitempty"`
	Error    string `json:"error,omitempty"`
}

func cmdPrint(args []string) error {
	fs := flag.NewFlagSet("print", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	opts := printOptions{}
	fs.StringVar(&opts.templatePath, "template", "", "path to .sld template")
	fs.StringVar(&opts.templateID, "template-id", "", "template id or name in the workspace database")
	fs.StringVar(&opts.dataPath, "data", "", "CSV, TSV, JSON, XLSX or XLSM data file")
	fs.StringVar(&opts.printerID, "printer", "zebra-zpl-203", "printer profile id")
	fs.StringVar(&opts.address, "address", "", "override printer address")
	fs.IntVar(&opts.copies, "copies", 1, "copies per record")
	fs.BoolVar(&opts.all, "all", false, "print every record")
	fs.IntVar(&opts.index, "index", 1, "1-based record index")
	fs.StringVar(&opts.mode, "mode", "", "native or raster")
	fs.IntVar(&opts.dpi, "dpi", 0, "203, 300 or 600")
	fs.BoolVar(&opts.dryRun, "dry-run", false, "render but do not send")
	fs.BoolVar(&opts.jsonOut, "json", false, "JSON output")
	fs.StringVar(&opts.logPath, "log", "", "append JSON-lines print log")
	fs.StringVar(&opts.storePath, "store", "", "workspace database path")
	fs.StringVar(&opts.idempotency, "idempotency-key", "", "idempotency key for safe retries")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if opts.templatePath == "" && opts.templateID == "" {
		return errors.New("--template or --template-id is required")
	}
	if opts.copies < 1 || opts.copies > 99 {
		return errors.New("--copies must be between 1 and 99")
	}

	st := openStore(opts.storePath)
	if opts.idempotency != "" && st == nil {
		var err error
		st, err = openStoreCreate(opts.storePath)
		if err != nil {
			return err
		}
	}
	defer func() { closeStore(st) }()

	tpl, err := loadTemplate(opts, st)
	if err != nil {
		return err
	}
	profile, err := loadProfile(opts, st)
	if err != nil {
		return err
	}
	rows, err := loadRows(opts.dataPath)
	if err != nil {
		return err
	}
	if opts.all && len(rows) == 0 {
		return errors.New("--all requires a data file with at least one record")
	}
	if !opts.all && len(rows) > 0 {
		if opts.index < 1 || opts.index > len(rows) {
			return fmt.Errorf("--index must be between 1 and %d", len(rows))
		}
		rows = []map[string]any{rows[opts.index-1]}
	}
	if len(rows) == 0 {
		rows = []map[string]any{nil}
	}
	var job *store.PrintJob
	if opts.idempotency != "" && !opts.dryRun {
		var duplicate bool
		job, duplicate, err = st.BeginPrintJob(opts.idempotency, "cli", tpl.Name, profile.ID)
		if err != nil {
			return err
		}
		if duplicate {
			summary := printSummary{
				OK: true, JobID: job.ID, Duplicate: true, Template: tpl.Name,
				Data: opts.dataPath, Printer: profile.ID, Address: profile.Address,
				Protocol: profile.Protocol, Rows: len(rows), Copies: opts.copies,
				Bytes: job.Bytes,
			}
			if opts.jsonOut {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				_ = enc.Encode(summary)
			} else {
				fmt.Printf("duplicate job %s already %s\n", job.ID, job.Status)
			}
			return nil
		}
	}

	if tpl.Code != nil {
		if st == nil {
			var codeErr error
			st, codeErr = openStoreCreate(opts.storePath)
			if codeErr != nil {
				return codeErr
			}
		}
		rows, err = applyCodeRule(tpl, rows, st, !opts.dryRun)
		if err != nil {
			return err
		}
	}

	summary := printSummary{
		OK: true, JobID: jobID(job), Template: tpl.Name, Data: opts.dataPath,
		Printer: profile.ID, Address: profile.Address, Protocol: profile.Protocol,
		Rows: len(rows), Copies: opts.copies, DryRun: opts.dryRun,
	}
	if opts.dryRun {
		for i, row := range rows {
			resolved := label.ResolveDataAt(tpl, row, label.ResolveOptions{Index: i})
			payload, err := print.Render(resolved, profile, opts.copies)
			if err != nil {
				summary.OK = false
				summary.Errors = append(summary.Errors, fmt.Sprintf("record %d: %v", i+1, err))
				continue
			}
			summary.Bytes += len(payload)
		}
	} else if opts.all && len(rows) > 1 {
		res, err := print.SendBatchWithCancel(tpl, profile, opts.copies, rows, nil)
		if res != nil {
			summary.Bytes = res.Bytes
			summary.Errors = append(summary.Errors, res.Errors...)
		}
		if err != nil {
			summary.OK = false
			summary.Errors = append(summary.Errors, err.Error())
		}
	} else {
		resolved := label.ResolveDataAt(tpl, rows[0], label.ResolveOptions{Index: 0})
		payload, err := print.Render(resolved, profile, opts.copies)
		if err != nil {
			summary.OK = false
			summary.Errors = append(summary.Errors, err.Error())
		} else {
			summary.Bytes = len(payload)
			if err := print.Send(profile.Address, payload); err != nil {
				summary.OK = false
				summary.Errors = append(summary.Errors, err.Error())
			}
		}
	}
	if !summary.OK {
		summary.OK = false
	}
	if job != nil {
		status := "sent"
		if !summary.OK {
			status = "failed"
		}
		errText := ""
		if !summary.OK {
			errText = strings.Join(summary.Errors, "; ")
		}
		if err := st.FinishPrintJob(job.ID, status, summary.Bytes, errText); err != nil {
			fmt.Fprintln(os.Stderr, "warning: could not finish print job:", err)
		}
	}

	if opts.logPath != "" {
		entry := logEntry{
			Time: time.Now().UTC().Format(time.RFC3339), Command: "print", JobID: summary.JobID,
			Template: summary.Template, Data: summary.Data, Printer: summary.Printer,
			Address: summary.Address, Protocol: summary.Protocol, Rows: summary.Rows,
			Copies: summary.Copies, Bytes: summary.Bytes, DryRun: summary.DryRun,
		}
		if !summary.OK {
			entry.Error = strings.Join(summary.Errors, "; ")
		}
		if err := appendLog(opts.logPath, entry); err != nil {
			fmt.Fprintln(os.Stderr, "warning: could not write log:", err)
		}
	}

	if opts.jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(summary)
	} else if summary.OK {
		if summary.DryRun {
			fmt.Printf("rendered %d record(s) for %s (%d bytes)\n", summary.Rows, summary.Address, summary.Bytes)
		} else {
			fmt.Printf("printed %d record(s) to %s (%d bytes)\n", summary.Rows, summary.Address, summary.Bytes)
		}
	} else {
		fmt.Fprintln(os.Stderr, "print failed:", strings.Join(summary.Errors, "; "))
	}
	if !summary.OK {
		return errors.New("print failed")
	}
	return nil
}

func applyCodeRule(tpl *label.Template, rows []map[string]any, st *store.Store, commit bool) ([]map[string]any, error) {
	if tpl == nil || tpl.Code == nil {
		return rows, nil
	}
	rule := *tpl.Code
	start, step := rule.Start, rule.Step
	if start == 0 {
		start = 1
	}
	if step == 0 {
		step = 1
	}
	now := time.Now()
	out := make([]map[string]any, len(rows))
	for i, row := range rows {
		key := label.CodeSequenceKey(rule, tpl.ID, row, now)
		seq := start + i*step
		if st != nil {
			var err error
			if commit {
				seq, err = st.NextSequence(key, start, step)
			} else {
				seq, err = st.PeekSequence(key, start, step, i)
			}
			if err != nil {
				return nil, err
			}
		}
		next := map[string]any{}
		for k, v := range row {
			next[k] = v
		}
		next["code"] = label.ResolveCode(rule, row, seq, now)
		out[i] = next
	}
	return out, nil
}

func cmdExport(args []string) error {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	templatePath := fs.String("template", "", "path to .sld template")
	templateID := fs.String("template-id", "", "template id or name in the workspace database")
	dataPath := fs.String("data", "", "CSV, TSV, JSON, XLSX or XLSM data file")
	format := fs.String("format", "svg", "svg, pdf, png or jpeg")
	output := fs.String("output", "", "output file (single) or ZIP (--all)")
	all := fs.Bool("all", false, "export every record")
	index := fs.Int("index", 1, "1-based record index")
	storePath := fs.String("store", "", "workspace database path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *templatePath == "" && *templateID == "" {
		return errors.New("--template or --template-id is required")
	}
	if strings.TrimSpace(*output) == "" {
		return errors.New("--output is required")
	}
	st := openStore(*storePath)
	defer closeStore(st)
	tpl, err := loadTemplate(printOptions{templatePath: *templatePath, templateID: *templateID}, st)
	if err != nil {
		return err
	}
	rows, err := loadRows(*dataPath)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		rows = []map[string]any{nil}
	}
	if tpl.Code != nil {
		rows, err = applyCodeRule(tpl, rows, st, false)
		if err != nil {
			return err
		}
	}
	var payload []byte
	if *all {
		payload, _, err = sldexport.BytesAll(tpl, rows, *format, tpl.Name)
	} else {
		if *index < 1 || *index > len(rows) {
			return fmt.Errorf("--index must be between 1 and %d", len(rows))
		}
		payload, _, err = sldexport.BytesAt(tpl, rows[*index-1], *format, *index-1)
	}
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*output), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(*output, payload, 0o644); err != nil {
		return err
	}
	fmt.Printf("exported %s (%d bytes)\n", *output, len(payload))
	return nil
}

func jobID(job *store.PrintJob) string {
	if job == nil {
		return ""
	}
	return job.ID
}

func cmdValidate(args []string) error {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	templatePath := fs.String("template", "", "path to .sld template")
	templateID := fs.String("template-id", "", "template id or name in the workspace database")
	dataPath := fs.String("data", "", "data file")
	jsonOut := fs.Bool("json", false, "JSON output")
	storePath := fs.String("store", "", "workspace database path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *templatePath == "" && *templateID == "" {
		return errors.New("--template or --template-id is required")
	}
	st := openStore(*storePath)
	defer closeStore(st)
	tpl, err := loadTemplate(printOptions{templatePath: *templatePath, templateID: *templateID}, st)
	if err != nil {
		return err
	}
	rows, err := loadRows(*dataPath)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		rows = []map[string]any{nil}
	}
	if tpl.Code != nil {
		rows, err = applyCodeRule(tpl, rows, st, false)
		if err != nil {
			return err
		}
	}
	type result struct {
		Record int              `json:"record"`
		Issues []validate.Issue `json:"issues"`
	}
	out := make([]result, 0, len(rows))
	hasError := false
	for i, row := range rows {
		issues := validate.Template(tpl, row, i)
		for _, issue := range issues {
			if issue.Severity == "error" {
				hasError = true
			}
		}
		out = append(out, result{Record: i + 1, Issues: issues})
	}
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
	} else {
		for _, r := range out {
			for _, issue := range r.Issues {
				fmt.Printf("record %d: %s: %s (%s)\n", r.Record, issue.Severity, issue.Message, issue.Code)
			}
		}
	}
	if hasError {
		return errors.New("validation failed")
	}
	return nil
}

func cmdPrinters(args []string) error {
	fs := flag.NewFlagSet("printers", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	jsonOut := fs.Bool("json", false, "JSON output")
	storePath := fs.String("store", "", "workspace database path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	st := openStore(*storePath)
	defer closeStore(st)
	profiles := allPrinterProfiles(st)
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(profiles)
	}
	for _, p := range profiles {
		fmt.Printf("%-24s %-6s %-8s %-20s %d dpi\n", p.ID, p.Protocol, p.Mode, p.Address, p.DPI)
	}
	return nil
}

func cmdTemplates(args []string) error {
	fs := flag.NewFlagSet("templates", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	jsonOut := fs.Bool("json", false, "JSON output")
	storePath := fs.String("store", "", "workspace database path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	st := openStore(*storePath)
	defer closeStore(st)
	if st == nil {
		return errors.New("workspace database not found")
	}
	list, err := st.ListTemplates()
	if err != nil {
		return err
	}
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(list)
	}
	for _, t := range list {
		fmt.Printf("%-28s %-32s v%d\n", t.ID, t.Name, t.Version)
	}
	if folder := templateFolder(st); folder != "" {
		entries, _ := os.ReadDir(folder)
		for _, entry := range entries {
			if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".sld") {
				continue
			}
			path := filepath.Join(folder, entry.Name())
			t, err := label.LoadFile(path)
			if err != nil {
				continue
			}
			fmt.Printf("%-28s %-32s %s\n", t.ID, t.Name, path)
		}
	}
	return nil
}

func loadTemplate(opts printOptions, st *store.Store) (*label.Template, error) {
	var t *label.Template
	if strings.TrimSpace(opts.templatePath) != "" {
		parsed, err := label.LoadFile(opts.templatePath)
		if err != nil {
			return nil, err
		}
		parsed.Name = strings.TrimSuffix(filepath.Base(opts.templatePath), filepath.Ext(opts.templatePath))
		t = parsed
	} else {
		if st == nil {
			return nil, errors.New("workspace database not found; use --template <file.sld>")
		}
		found, err := st.FindTemplate(opts.templateID)
		if err != nil {
			return nil, err
		}
		if found == nil {
			found, err = findFolderTemplate(st, opts.templateID)
			if err != nil {
				return nil, err
			}
		}
		if found == nil {
			return nil, fmt.Errorf("template %q not found", opts.templateID)
		}
		t = found
	}
	if t == nil {
		return nil, errors.New("template is nil")
	}
	return t, nil
}

func templateFolder(st *store.Store) string {
	if s, err := shared.Load(); err == nil && strings.TrimSpace(s.TemplateFolder) != "" {
		return s.TemplateFolder
	}
	if st != nil {
		if folder, err := st.GetSetting("template_folder"); err == nil && strings.TrimSpace(folder) != "" {
			return folder
		}
	}
	return shared.DefaultTemplateFolder()
}

func findFolderTemplate(st *store.Store, idOrName string) (*label.Template, error) {
	if st == nil {
		return nil, nil
	}
	folder := templateFolder(st)
	if strings.TrimSpace(folder) == "" {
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
		path := filepath.Join(folder, entry.Name())
		t, err := label.LoadFile(path)
		if err != nil {
			continue
		}
		if t.ID == idOrName || strings.EqualFold(t.Name, idOrName) {
			return t, nil
		}
	}
	return nil, nil
}

func loadRows(path string) ([]map[string]any, error) {
	if strings.TrimSpace(path) == "" {
		return nil, nil
	}
	table, err := dataset.LoadFile(path)
	if err != nil {
		return nil, err
	}
	return table.Rows, nil
}

func loadProfile(opts printOptions, st *store.Store) (print.Profile, error) {
	profile, ok := findPrinterProfile(allPrinterProfiles(st), opts.printerID)
	if !ok {
		return print.Profile{}, fmt.Errorf("unknown printer %q", opts.printerID)
	}
	if strings.TrimSpace(opts.address) != "" {
		profile.Address = opts.address
	}
	if strings.TrimSpace(opts.mode) != "" {
		profile.Mode = strings.TrimSpace(opts.mode)
	}
	if opts.dpi > 0 {
		profile.DPI = opts.dpi
	}
	if profile.Mode != "native" && profile.Mode != "raster" {
		return print.Profile{}, fmt.Errorf("mode must be native or raster")
	}
	return profile, nil
}

func allPrinterProfiles(st *store.Store) []print.Profile {
	profiles := print.DefaultProfiles()
	if st == nil {
		return profiles
	}
	overrides, err := st.ListPrinterSettings()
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

func findPrinterProfile(profiles []print.Profile, id string) (print.Profile, bool) {
	for _, p := range profiles {
		if p.ID == id {
			return p, true
		}
	}
	return print.Profile{}, false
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

func openStoreCreate(path string) (*store.Store, error) {
	if strings.TrimSpace(path) == "" {
		p, err := store.DefaultPath()
		if err != nil {
			return nil, err
		}
		path = p
	}
	return store.Open(path)
}

func openStore(path string) *store.Store {
	if strings.TrimSpace(path) == "" {
		p, err := store.DefaultPath()
		if err != nil {
			return nil
		}
		path = p
	}
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	st, err := store.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: could not open workspace store:", err)
		return nil
	}
	return st
}

func closeStore(st *store.Store) {
	if st != nil {
		_ = st.Close()
	}
}

func appendLog(path string, entry logEntry) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	return enc.Encode(entry)
}
