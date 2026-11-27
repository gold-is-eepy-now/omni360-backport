package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

// userCacheDir is os.UserCacheDir, which Go 1.10 - the Mac 10.9 build's
// toolchain - doesn't have. The same folders: %LocalAppData% on Windows,
// ~/Library/Caches on a Mac, $XDG_CACHE_HOME or ~/.cache elsewhere.
func userCacheDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		if dir := os.Getenv("LocalAppData"); dir != "" {
			return dir, nil
		}
		return "", errors.New("%LocalAppData% is not defined")
	case "darwin":
		if home := os.Getenv("HOME"); home != "" {
			return filepath.Join(home, "Library", "Caches"), nil
		}
		return "", errors.New("$HOME is not defined")
	}
	if dir := os.Getenv("XDG_CACHE_HOME"); dir != "" {
		return dir, nil
	}
	if home := os.Getenv("HOME"); home != "" {
		return filepath.Join(home, ".cache"), nil
	}
	return "", errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")
}
