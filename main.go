package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"latintranslator/internal/app"
	"latintranslator/internal/whitaker"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	engine, err := whitaker.NewDefault()
	if err != nil {
		log.Fatalf("load Whitaker data: %v", err)
	}

	application := app.New(engine)

	err = wails.Run(&options.App{
		Title:            "LatinWords — Go Whitaker's WORDS",
		Width:            1180,
		Height:           820,
		MinWidth:         840,
		MinHeight:        600,
		WindowStartState: options.Maximised,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 18, G: 22, B: 30, A: 1},
		OnStartup:        application.Startup,
		Bind: []any{
			application,
		},
	})
	if err != nil {
		log.Fatalf("wails run: %v", err)
	}
}
