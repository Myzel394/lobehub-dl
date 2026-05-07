package main

import (
	"os"
	"path/filepath"
)

// FilePath represents a path on the file system.
type FilePath string

// ResolveDestination returns the absolute path where the skill should be extracted.
func ResolveDestination(dest, tool, identifier string) (FilePath, error) {
	if dest != "" {
		return expandHome(dest)
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	if tool != "" {
		return FilePath(filepath.Join(homeDir, "."+tool, "skills", identifier)), nil
	}

	return FilePath(filepath.Join(homeDir, ".agents", "skills", identifier)), nil
}

func expandHome(path string) (FilePath, error) {
	if path == "~" || (len(path) > 1 && path[:2] == "~/") {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return FilePath(filepath.Join(homeDir, path[1:])), nil
	}
	return FilePath(path), nil
}
