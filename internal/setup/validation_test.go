package setup

import (
	"strings"
	"testing"
)

func TestValidateSystemState(t *testing.T) {
	checks := ValidateSystemState(SystemState{
		HasFlatpak:     true,
		HasFlathub:     false,
		HasGnomePlugin: true,
	})

	if len(checks) != 3 {
		t.Fatalf("expected 3 checks, got %d", len(checks))
	}
	if !checks[0].Passed {
		t.Fatalf("expected flatpak check to pass")
	}
	if checks[1].Passed {
		t.Fatalf("expected flathub check to fail")
	}
}

func TestValidateSystemStateWithSkippedOptions(t *testing.T) {
	checks := ValidateSystemStateWithOptions(SystemState{
		HasFlatpak: true,
	}, SetupOptions{
		AddFlathub:           false,
		InstallAppStore:      false,
		InstallGnomeSoftware: false,
	})

	if !checks[1].Passed || !strings.Contains(checks[1].Message, "not selected") {
		t.Fatalf("expected skipped Flathub validation to pass with skip message: %#v", checks[1])
	}
	if !checks[2].Passed || !strings.Contains(checks[2].Message, "not selected") {
		t.Fatalf("expected skipped app-store validation to pass with skip message: %#v", checks[2])
	}
}

func TestRenderValidationChecks(t *testing.T) {
	rendered := RenderValidationChecks([]ValidationCheck{
		{Name: "Flatpak command", Passed: true, Message: "flatpak was found"},
		{Name: "Flathub remote", Passed: false, Message: "flathub remote is not configured"},
	})

	for _, want := range []string{"Validation", "OK: Flatpak command", "FAIL: Flathub remote"} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("expected %q in %q", want, rendered)
		}
	}
}
