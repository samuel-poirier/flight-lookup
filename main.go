package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend
var assets embed.FS

func main() {
	windowedFlag := flag.Bool("windowed", false, "run in a 1024x600 window instead of fullscreen")
	flag.Parse()
	windowed := *windowedFlag || envTruthy(os.Getenv("FLIGHT_LOOKUP_WINDOWED"))

	svc, err := newApp()
	if err != nil {
		log.Fatal(err)
	}

	frontend, err := fs.Sub(assets, "frontend")
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:        "Flight Lookup",
		Description: "Overhead departure board for nearby flights",
		Services: []application.Service{
			application.NewService(svc),
		},
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(frontend),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})
	svc.quitter = app.Quit

	opts := application.WebviewWindowOptions{
		Title:     "Flight Lookup",
		Width:     1024,
		Height:    600,
		MinWidth:  1024,
		MinHeight: 600,
		Frameless: true,
		URL:       "/",
		KeyBindings: map[string]func(window application.Window){
			"escape": func(window application.Window) {},
		},
		Mac: application.MacWindow{
			DisableEscapeExitsFullscreen: true,
		},
		Linux: application.LinuxWindow{
			WebviewGpuPolicy: application.WebviewGpuPolicyNever,
		},
	}
	if windowed {
		opts.StartState = application.WindowStateNormal
	} else {
		opts.StartState = application.WindowStateFullscreen
	}
	app.Window.NewWithOptions(opts)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func envTruthy(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}
