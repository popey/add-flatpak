package setup

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const ExportedHelperName = "AddFlatpak"
const ExportedLauncherName = "EnableFlatpak.desktop"
const LegacyExportedLauncherName = "AddFlatpak.desktop"
const StableSnapHelperPath = "/snap/add-flatpak/current/bin/add-flatpak"
const StableSnapIconPath = "/snap/add-flatpak/current/meta/gui/add-flatpak.png"

type ExportResult struct {
	SourcePath   string
	LauncherPath string
	Trusted      bool
	TrustWarning string
}

func HostHomeFromEnv(getenv func(string) string) string {
	if home := getenv("SNAP_REAL_HOME"); home != "" {
		return home
	}
	return getenv("HOME")
}

func DesktopExportPath(home string) (string, error) {
	desktop, err := DesktopExportDir(home)
	if err != nil {
		return "", err
	}
	return filepath.Join(desktop, ExportedHelperName), nil
}

func DesktopExportDir(home string) (string, error) {
	if home == "" {
		return "", fmt.Errorf("could not determine the user's home directory")
	}
	desktopCandidates := []string{filepath.Join(home, "Desktop")}
	if xdgDesktop := readXDGDesktopDir(home); xdgDesktop != "" && xdgDesktop != desktopCandidates[0] {
		desktopCandidates = append(desktopCandidates, xdgDesktop)
	}
	for _, desktop := range desktopCandidates {
		info, err := os.Stat(desktop)
		if err == nil && info.IsDir() {
			return desktop, nil
		}
	}
	return "", fmt.Errorf("could not find a Desktop folder; checked %s", strings.Join(desktopCandidates, ", "))
}

func readXDGDesktopDir(home string) string {
	data, err := os.ReadFile(filepath.Join(home, ".config", "user-dirs.dirs"))
	if err != nil {
		return ""
	}
	return parseXDGDesktopDir(string(data), home)
}

func parseXDGDesktopDir(content string, home string) string {
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || key != "XDG_DESKTOP_DIR" {
			continue
		}
		value = unquoteOSReleaseValue(value)
		value = strings.ReplaceAll(value, "$HOME", home)
		if !filepath.IsAbs(value) {
			value = filepath.Join(home, value)
		}
		return filepath.Clean(value)
	}
	return ""
}

func ExportCurrentExecutable() (ExportResult, error) {
	source, err := os.Executable()
	if err != nil {
		return ExportResult{}, fmt.Errorf("could not locate current executable: %w", err)
	}
	desktop, err := DesktopExportDir(HostHomeFromEnv(os.Getenv))
	if err != nil {
		return ExportResult{}, err
	}
	RemoveLegacyExportedHelper(filepath.Join(desktop, ExportedHelperName))
	RemoveLegacyExportedHelper(filepath.Join(desktop, LegacyExportedLauncherName))
	launcher := filepath.Join(desktop, ExportedLauncherName)
	if err := WriteDesktopLauncher(launcher, StableSnapHelperPath); err != nil {
		return ExportResult{}, err
	}
	result := ExportResult{SourcePath: source, LauncherPath: launcher}
	if err := MarkDesktopLauncherTrusted(launcher); err != nil {
		result.TrustWarning = err.Error()
	} else {
		result.Trusted = true
	}
	return result, nil
}

func DesktopLauncherPathForHelper(helperPath string) string {
	return filepath.Join(filepath.Dir(helperPath), ExportedLauncherName)
}

func WriteDesktopLauncher(launcherPath string, helperPath string) error {
	return WriteDesktopLauncherWithIcon(launcherPath, helperPath, StableSnapIconPath)
}

func WriteDesktopLauncherWithIcon(launcherPath string, helperPath string, iconPath string) error {
	content := strings.Join([]string{
		"[Desktop Entry]",
		"Type=Application",
		"Name=Enable Flatpak",
		"GenericName=Flatpak setup helper",
		"Comment=Enable Flatpak support on this system",
		"Exec=" + quoteDesktopExecPath(helperPath),
		"Icon=" + iconPath,
		"Terminal=false",
		"Categories=System;Settings;",
		"",
	}, "\n")
	if err := os.WriteFile(launcherPath, []byte(content), 0755); err != nil {
		return fmt.Errorf("could not write desktop launcher at %s: %w", launcherPath, err)
	}
	if err := os.Chmod(launcherPath, 0755); err != nil {
		return fmt.Errorf("could not make desktop launcher executable: %w", err)
	}
	return nil
}

func quoteDesktopExecPath(path string) string {
	escaped := strings.ReplaceAll(path, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return `"` + escaped + `"`
}

func MarkDesktopLauncherTrusted(launcherPath string) error {
	if err := exec.Command("gio", "set", launcherPath, "metadata::trusted", "true").Run(); err != nil {
		return fmt.Errorf("could not mark desktop launcher trusted: %w", err)
	}
	return nil
}

func RemoveLegacyExportedHelper(path string) {
	_ = os.Remove(path)
}
