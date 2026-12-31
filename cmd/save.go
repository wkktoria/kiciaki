package main

import (
	"os"
	"path/filepath"
)

func saveImage(data []byte, imageName string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	downloads := filepath.Join(home, "Downloads")
	if err := os.MkdirAll(downloads, 0755); err != nil {
		return "", err
	}

	filename := filepath.Join(downloads, imageName+".png")
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return "", err
	}

	return filename, nil
}
