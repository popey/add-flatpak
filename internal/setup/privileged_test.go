package setup

import (
	"reflect"
	"testing"
)

func TestPrivilegedSetupCommandUsesOnePkexec(t *testing.T) {
	got := PrivilegedSetupCommand("/snap/add-flatpak/current/bin/add-flatpak", SetupOptions{
		AddFlathub:           true,
		InstallAppStore:      true,
		InstallGnomeSoftware: false,
	})
	want := []string{
		"pkexec",
		"/snap/add-flatpak/current/bin/add-flatpak",
		"--privileged-setup",
		"--add-flathub=true",
		"--install-app-store=true",
		"--install-gnome-software=false",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected command %#v, got %#v", want, got)
	}
}
