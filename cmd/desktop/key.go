package main

import (
	"database/sql"
	"errors"
	"log/slog"

	"github.com/zalando/go-keyring"

	"github.com/hackmajoris/wealth-me/pkg/app"
	"github.com/hackmajoris/wealth-me/pkg/config"
	"github.com/hackmajoris/wealth-me/pkg/database"
)

// errCanceled is returned when the user dismisses the key prompt.
var errCanceled = errors.New("canceled")

const (
	keychainService = "Wealth Me"
	keychainUser    = "db-key"
	maxKeyPrompts   = 3
)

// openDB opens the database with DB_KEY or, when unset, the key stored in the
// OS keychain. If that key does not fit, it asks for one and stores it once
// it opens the database. An app started from Finder has no environment, so
// the keychain is where the key lives between launches.
func openDB(cfg *config.Config, log *slog.Logger) (*sql.DB, error) {
	fromEnv := cfg.DBKey != ""
	var stored string
	if !fromEnv {
		if k, err := keyring.Get(keychainService, keychainUser); err == nil {
			stored = k
			cfg.DBKey = k
		}
	}

	for prompts := 0; ; prompts++ {
		db, err := app.Open(cfg, log)
		if err == nil {
			if !fromEnv && cfg.DBKey != stored {
				if err := keyring.Set(keychainService, keychainUser, cfg.DBKey); err != nil {
					log.Warn("store key in keychain", "err", err)
				}
			}
			return db, nil
		}
		if !errors.Is(err, database.ErrWrongKey) || fromEnv || prompts == maxKeyPrompts {
			return nil, err
		}

		msg := "Enter the encryption key for your Wealth Me database."
		if prompts > 0 {
			msg = "That key did not open the database. Check it and try again."
		}
		key, err := promptKey(msg)
		if err != nil {
			return nil, err
		}
		cfg.DBKey = key
	}
}
