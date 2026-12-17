//go:build windows

package platform

import (
	"fmt"
	"os"
	"path/filepath"
)

func findSystemFont(name string) (fontPath string, err error) {
	var searchDirs []string
	if winDir := os.Getenv("WINDIR"); winDir != "" {
		searchDirs = append(searchDirs, filepath.Join(winDir, "Fonts"))
	} else {
		searchDirs = append(searchDirs, `C:\Windows\Fonts`)
	}

	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		searchDirs = append(searchDirs, filepath.Join(localAppData, "Microsoft", "Windows", "Fonts"))
	}
	for _, dir := range searchDirs {
		p := filepath.Join(dir, name)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, nil
		}

	}
	return "", fmt.Errorf("system font %q not found", name)
}
