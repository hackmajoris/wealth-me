package database_test

import (
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/hackmajoris/wealth-me/pkg/database"
)

func TestOpenKey(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	tests := []struct {
		name    string
		key     string
		wantErr error
	}{
		{name: "right key", key: "secret"},
		{name: "wrong key", key: "nope", wantErr: database.ErrWrongKey},
		{name: "no key", key: "", wantErr: database.ErrWrongKey},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "enc.db")
			db, err := database.Open(path, "secret", log)
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			if err := database.Migrate(db); err != nil {
				t.Fatalf("migrate: %v", err)
			}
			_ = db.Close()

			db, err = database.Open(path, tt.key, log)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if db != nil {
				_ = db.Close()
			}
		})
	}
}
