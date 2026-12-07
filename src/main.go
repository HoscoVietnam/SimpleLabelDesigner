package main

import (
	"context"
	"embed"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

func main() {
	if hasHeadlessArg(os.Args[1:]) {
		runHeadless()
		return
	}

	app := NewApp()
	app.SetInitialFile(findSLDPath(os.Args[1:]))

	err := wails.Run(&options.App{
		Title:     "Simple Label Designer",
		Width:     1440,
		Height:    850,
		MinWidth:  1100,
		MinHeight: 680,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 244, G: 245, B: 247, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.beforeClose,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "com.withcoresystem.sld",
			OnSecondInstanceLaunch: func(data options.SecondInstanceData) {
				go app.HandleSecondInstance(data.Args)
			},
		},
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			Theme: windows.Light,
		},
		Linux: &linux.Options{
			ProgramName:      "sld",
			Icon:             appIcon,
			WebviewGpuPolicy: linux.WebviewGpuPolicyOnDemand,
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}

func hasHeadlessArg(args []string) bool {
	for _, arg := range args {
		if arg == "--headless" || arg == "--service" {
			return true
		}
	}
	return false
}

func runHeadless() {
	app := NewApp()
	if err := app.startHeadless(); err != nil {
		log.Fatal(err)
	}
	defer app.shutdown(context.Background())

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	<-signals
}
