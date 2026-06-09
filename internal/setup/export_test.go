package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHostHomeFromEnvPrefersSnapRealHome(t *testing.T) {
	home := HostHomeFromEnv(func(key string) string {
		switch key {
		case "SNAP_REAL_HOME":
			return "/home/real"
		case "HOME":
			return "/home/snap"
		default:
			return ""
		}
	})

	if home != "/home/real" {
		t.Fatalf("expected SNAP_REAL_HOME, got %q", home)
	}
}

func TestHostHomeFromEnvFallsBackToHome(t *testing.T) {
	home := HostHomeFromEnv(func(key string) string {
		if key == "HOME" {
			return "/home/user"
		}
		return ""
	})

	if home != "/home/user" {
		t.Fatalf("expected HOME fallback, got %q", home)
	}
}

func TestDesktopExportPath(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, "Desktop"), 0755); err != nil {
		t.Fatal(err)
	}

	path, err := DesktopExportPath(home)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, "Desktop", ExportedHelperName)
	if path != want {
		t.Fatalf("expected %q, got %q", want, path)
	}
}

func TestDesktopExportDir(t *testing.T) {
	home := t.TempDir()
	desktop := filepath.Join(home, "Desktop")
	if err := os.Mkdir(desktop, 0755); err != nil {
		t.Fatal(err)
	}

	got, err := DesktopExportDir(home)
	if err != nil {
		t.Fatal(err)
	}
	if got != desktop {
		t.Fatalf("expected %q, got %q", desktop, got)
	}
}

func TestDesktopExportPathRequiresDesktopDirectory(t *testing.T) {
	if _, err := DesktopExportPath(t.TempDir()); err == nil {
		t.Fatalf("expected missing Desktop error")
	}
}

func TestDesktopExportPathUsesXDGDesktopFallback(t *testing.T) {
	home := t.TempDir()
	xdgDesktop := filepath.Join(home, "Worksurface")
	if err := os.MkdirAll(filepath.Join(home, ".config"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(xdgDesktop, 0755); err != nil {
		t.Fatal(err)
	}
	config := `XDG_DESKTOP_DIR="$HOME/Worksurface"` + "\n"
	if err := os.WriteFile(filepath.Join(home, ".config", "user-dirs.dirs"), []byte(config), 0644); err != nil {
		t.Fatal(err)
	}

	path, err := DesktopExportPath(home)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(xdgDesktop, ExportedHelperName)
	if path != want {
		t.Fatalf("expected %q, got %q", want, path)
	}
}

func TestParseXDGDesktopDir(t *testing.T) {
	got := parseXDGDesktopDir(`XDG_DESKTOP_DIR="$HOME/My Desktop"`, "/home/me")
	want := "/home/me/My Desktop"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestDesktopLauncherPathForHelper(t *testing.T) {
	got := DesktopLauncherPathForHelper("/home/me/Desktop/AddFlatpak")
	want := "/home/me/Desktop/EnableFlatpak.desktop"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestWriteDesktopLauncher(t *testing.T) {
	dir := t.TempDir()
	launcher := filepath.Join(dir, "EnableFlatpak.desktop")
	helper := filepath.Join(dir, "AddFlatpak")
	icon := filepath.Join(dir, "add-flatpak.png")

	if err := WriteDesktopLauncherWithIcon(launcher, helper, icon); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(launcher)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	for _, want := range []string{
		"[Desktop Entry]",
		"Name=Enable Flatpak",
		`Exec="` + helper + `"`,
		"Icon=" + icon,
		"Terminal=false",
	} {
		if !strings.Contains(content, want) {
			t.Fatalf("expected launcher to contain %q, got %q", want, content)
		}
	}
	info, err := os.Stat(launcher)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0755 {
		t.Fatalf("expected executable launcher mode 0755, got %v", info.Mode().Perm())
	}
}

func TestRemoveLegacyExportedHelper(t *testing.T) {
	path := filepath.Join(t.TempDir(), "AddFlatpak")
	if err := os.WriteFile(path, []byte("old helper"), 0755); err != nil {
		t.Fatal(err)
	}

	RemoveLegacyExportedHelper(path)

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected legacy helper to be removed, got %v", err)
	}
}
