//go:build windows

package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	runKeyPath    = `Software\Microsoft\Windows\CurrentVersion\Run`
	autostartName = "autoduck"
)

func installAutoStart() error {
	exe, err := currentExePath()
	if err != nil {
		return err
	}
	if shim, ok := scoopShimPath(exe); ok {
		exe = shim
	}

	data := fmt.Sprintf(`"%s"`, exe)

	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("opening run key: %w", err)
	}
	defer key.Close()
	cur, _, err := key.GetStringValue(autostartName)
	if err == nil && cur == data {
		return nil
	}
	if err := key.SetStringValue(autostartName, data); err != nil {
		return fmt.Errorf("setting run value: %w", err)
	}
	return nil
}
func uninstallAutoStart() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("opening run key: %w", err)
	}
	defer key.Close()

	if err := key.DeleteValue(autostartName); err != nil && err != registry.ErrNotExist {
		return fmt.Errorf("deleting run value: %w", err)
	}
	return nil
}
func isAutoStartEnabled() (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false, fmt.Errorf("opening run key: %w", err)
	}
	defer key.Close()

	_, _, err = key.GetStringValue(autostartName)
	if err == registry.ErrNotExist {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("reading run value: %w", err)
	}
	return true, nil
}

func currentExePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("getting executable path: %w", err)
	}
	if _, err := filepath.Abs(exe); err != nil {
		return "", fmt.Errorf("getting abs path: %w", err)
	}
	return exe, nil
}

func scoopShimPath(exe string) (string, bool) {
	roots := []string{}
	if v := os.Getenv("SCOOP"); v != "" {
		roots = append(roots, v)
	}
	if v := os.Getenv("SCOOP_GLOBAL"); v != "" {
		roots = append(roots, v)
	}
	roots = append(roots, filepath.Join(os.Getenv("USERPROFILE"), "scoop"))
	for _, root := range roots {
		if withinDir(exe, root) {
			return filepath.Join(root, "shims", autostartName+".exe"), true
		}
	}
	return "", false
}

func withinDir(path, dir string) bool {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(absDir, path)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)
	return rel != "." && !strings.HasPrefix(rel, "../")
}
