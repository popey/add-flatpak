package setup

import "strings"

type ValidationCheck struct {
	Name    string
	Passed  bool
	Message string
}

func ValidateSystemState(state SystemState) []ValidationCheck {
	return ValidateSystemStateWithOptions(state, DefaultSetupOptions())
}

func ValidateSystemStateWithOptions(state SystemState, options SetupOptions) []ValidationCheck {
	checks := []ValidationCheck{
		{
			Name:    "Flatpak command",
			Passed:  state.HasFlatpak,
			Message: passFailMessage(state.HasFlatpak, "flatpak was found", "flatpak was not found"),
		},
		{
			Name:    "Flathub remote",
			Passed:  !options.AddFlathub || state.HasFlathub,
			Message: flathubValidationMessage(state.HasFlathub, options.AddFlathub),
		},
	}

	if !options.InstallAppStore {
		checks = append(checks, ValidationCheck{
			Name:    "App-store Flatpak integration",
			Passed:  true,
			Message: "app-store Flatpak integration was not selected",
		})
		return checks
	}

	plugin := AppStorePluginForDesktop(state, options)
	if len(plugin.Packages) == 0 {
		checks = append(checks, ValidationCheck{
			Name:    "App-store Flatpak integration",
			Passed:  true,
			Message: "no app-store Flatpak integration package selected for this desktop environment",
		})
		return checks
	}
	for _, pkg := range plugin.Packages {
		checks = append(checks, ValidationCheck{
			Name:    pkg.Description,
			Passed:  pkg.Installed,
			Message: passFailMessage(pkg.Installed, pkg.Name+" is installed", pkg.Name+" is not installed"),
		})
	}
	return checks
}

func flathubValidationMessage(hasFlathub bool, selected bool) string {
	if !selected {
		return "adding Flathub was not selected"
	}
	return passFailMessage(hasFlathub, "flathub remote is configured", "flathub remote is not configured")
}

func passFailMessage(passed bool, pass string, fail string) string {
	if passed {
		return pass
	}
	return fail
}

func RenderValidationChecks(checks []ValidationCheck) string {
	var b strings.Builder
	b.WriteString("Validation\n")
	for _, check := range checks {
		marker := "FAIL"
		if check.Passed {
			marker = "OK"
		}
		b.WriteString("- ")
		b.WriteString(marker)
		b.WriteString(": ")
		b.WriteString(check.Name)
		b.WriteString(" - ")
		b.WriteString(check.Message)
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}
