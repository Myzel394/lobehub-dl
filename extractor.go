package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ExtractRelevantFiles extracts only the relevant skill files from the zip data to destDir
// It uses Go 1.24/1.25+ os.Root API to securely prevent path traversal/zip slip attacks.
func ExtractRelevantFiles(data []byte, destDir FilePath) error {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("failed to read zip data: %w", err)
	}

	// Open the destination directory as a secure Root
	root, err := os.OpenRoot(string(destDir))
	if err != nil {
		return fmt.Errorf("failed to open root directory %s: %w", destDir, err)
	}
	defer root.Close()

	extractedCount := 0

	for _, file := range reader.File {
		cleanName := filepath.Clean(file.Name)
		
		if !isFileRelevant(cleanName) {
			continue
		}

		if file.FileInfo().IsDir() {
			// Create directory securely within the root
			// (Go 1.25+ os.Root supports MkdirAll)
			root.MkdirAll(cleanName, os.ModePerm)
			continue
		}

		// Ensure the parent directory exists securely within the root
		if err := root.MkdirAll(filepath.Dir(cleanName), os.ModePerm); err != nil {
			return fmt.Errorf("failed to create directory for %s: %w", cleanName, err)
		}

		if err := extractFileSecure(root, file, cleanName); err != nil {
			return err
		}
		
		fmt.Printf("Extracted: %s\n", cleanName)
		extractedCount++
	}

	if extractedCount == 0 {
		fmt.Println("Warning: No relevant files found in the downloaded package.")
	}

	return nil
}

func isFileRelevant(name string) bool {
	// Normalize separators for checks
	name = filepath.ToSlash(name)
	
	if name == "SKILL.md" {
		return true
	}
	if strings.HasPrefix(name, "references/") || strings.HasPrefix(name, "templates/") || strings.HasPrefix(name, "scripts/") {
		return true
	}
	return false
}

func extractFileSecure(root *os.Root, file *zip.File, target string) error {
	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open file %s in zip: %w", file.Name, err)
	}
	defer src.Close()

	// Open the file securely bounded to the root directory
	dst, err := root.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
	if err != nil {
		// Fallback for files with unsupported modes or strange zip issues
		return fmt.Errorf("failed to create target file %s in root: %w", target, err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return fmt.Errorf("failed to copy file contents to %s: %w", target, err)
	}

	return nil
}

// PrintSkillContent extracts and prints the SKILL.md file to stdout
func PrintSkillContent(data []byte) error {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("failed to read zip data: %w", err)
	}

	for _, file := range reader.File {
		cleanName := filepath.Clean(file.Name)
		if filepath.ToSlash(cleanName) == "SKILL.md" {
			src, err := file.Open()
			if err != nil {
				return fmt.Errorf("failed to open SKILL.md in zip: %w", err)
			}
			defer src.Close()

			if _, err := io.Copy(os.Stdout, src); err != nil {
				return fmt.Errorf("failed to print SKILL.md: %w", err)
			}
			return nil
		}
	}

	return fmt.Errorf("SKILL.md not found in the downloaded package")
}
