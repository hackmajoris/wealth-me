package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"

	"github.com/hackmajoris/wealth-me/pkg/app"
	"github.com/hackmajoris/wealth-me/pkg/config"
	"github.com/hackmajoris/wealth-me/pkg/logger"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(_ []string, out io.Writer) error {
	log := logger.New()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := app.Open(cfg, log)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	listener, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	actualPort := listener.Addr().(*net.TCPAddr).Port
	_, _ = fmt.Fprintf(out, "Server running on http://localhost:%d\n", actualPort)
	return http.Serve(listener, app.Handler(db, cfg, log))
}
