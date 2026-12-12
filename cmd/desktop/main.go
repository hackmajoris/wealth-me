// Command desktop runs wealth-me as a native window (Wails). The webview is
// served by the same handler as cmd/server, so there is no port to open.
//
// Build with: make desktop
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	goruntime "runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"github.com/hackmajoris/wealth-me/pkg/app"
	"github.com/hackmajoris/wealth-me/pkg/config"
	"github.com/hackmajoris/wealth-me/pkg/logger"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		if errors.Is(err, errCanceled) {
			return
		}
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		showError(err.Error())
		os.Exit(1)
	}
}

func run(_ []string, _ io.Writer) error {
	log := logger.New()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := openDB(cfg, log)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	return wails.Run(&options.App{
		Title:     "Wealth Me",
		Width:     1440,
		Height:    900,
		MinWidth:  960,
		MinHeight: 640,
		Menu:      appMenu(),
		AssetServer: &assetserver.Options{
			Handler: app.Handler(db, cfg, log),
		},
	})
}

// appMenu returns the macOS app and edit menus; without the edit menu the
// webview ignores copy and paste shortcuts. Other platforms get none.
func appMenu() *menu.Menu {
	if goruntime.GOOS != "darwin" {
		return nil
	}
	return menu.NewMenuFromItems(menu.AppMenu(), menu.EditMenu(), menu.WindowMenu())
}
