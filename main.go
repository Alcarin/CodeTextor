package main

import (
	"CodeTextor/backend/pkg/config"
	"CodeTextor/backend/pkg/utils"
	"embed"
	"log"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed VERSION
var embeddedVersion string

func init() {
	if v := strings.TrimSpace(embeddedVersion); v != "" && (config.Version == "" || config.Version == "0.0.0-dev") {
		config.Version = v
	}
}

func main() {
	_, closeDevLog := utils.InitDevFileLogger()
	defer closeDevLog()

	appService := NewApp()

	// Wails v3 application lifecycle: application.New -> Window -> Run
	// Source: https://v3.wails.io/migration/v2-to-v3/
	app := application.New(application.Options{
		Name:        "CodeTextor",
		Description: "CodeTextor - Semantic Code Indexing and MCP Server",
		Services: []application.Service{
			application.NewService(appService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "CodeTextor",
		Width:            1040,
		Height:           768,
		Frameless:        true,
		BackgroundColour: application.NewRGB(15, 18, 25),
		URL:              "/",
		Windows: application.WindowsWindow{
			NonClientRegionSupport: true,
		},
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
