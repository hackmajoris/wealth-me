//go:build !darwin

package main

import "errors"

func promptKey(string) (string, error) {
	return "", errors.New("database is encrypted: set DB_KEY")
}

func showError(string) {}
