package setup

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const FlathubRemoteURL = "https://dl.flathub.org/repo/flathub.flatpakrepo"

var SupportedUbuntuVersions = map[string]bool{
	"22.04": true,
	"24.04": true,
	"26.04": true,
}

type SystemState struct {
	InSnap           bool
	OS               OSRelease
	Desktop          string
	HasApt           bool
	HasPkexec        bool
	HasFlatpak       bool
	HasGnomeSoftware bool
	HasGnomePlugin   bool
	HasKDEPlugin     bool
	HasFlathub       bool
}

type SetupOptions struct {
	AddFlathub           bool
	InstallAppStore      bool
	InstallGnomeSoftware bool
}

func DefaultSetupOptions() SetupOptions {
	return SetupOptions{
		AddFlathub:           true,
		InstallAppStore:      true,
		InstallGnomeSoftware: true,
	}
}

type Action struct {
	Description       string
	Command           []string
	RequiresPrivilege bool
}

func (a Action) CommandString() string {
	return strings.Join(a.Command, " ")
}

func (a Action) ExecutionCommand() []string {
	if !a.RequiresPrivilege {
		return append([]string{}, a.Command...)
	}
	command := make([]string, 0, len(a.Command)+1)
	command = append(command, "pkexec")
	command = append(command, a.Command...)
	return command
}

func (a Action) ExecutionCommandString() string {
	return strings.Join(a.ExecutionCommand(), " ")
}

type SetupPlan struct {
	Supported bool
	Blocked   bool
	Summary   string
	Messages  []string
	Actions   []Action
}

func DetectSystemState() SystemState {
	osr, _ := ReadOSRelease("/etc/os-release")
	return SystemState{
		InSnap:           IsRunningInSnap(),
		OS:               osr,
		Desktop:          DetectDesktop(os.Getenv),
		HasApt:           commandExists("apt"),
		HasPkexec:        commandExists("pkexec"),
		HasFlatpak:       commandExists("flatpak"),
		HasGnomeSoftware: PackageInstalled("gnome-software"),
		HasGnomePlugin:   PackageInstalled("gnome-software-plugin-flatpak"),
		HasKDEPlugin:     PackageInstalled("plasma-discover-backend-flatpak"),
		HasFlathub:       FlathubEnabled(),
	}
}

func IsRunningInSnap() bool {
	_, snap := os.LookupEnv("SNAP")
	return snap
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func PackageInstalled(name string) bool {
	cmd := exec.Command("dpkg-query", "-W", "-f=${Status}", name)
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return ParseDpkgStatusInstalled(string(output))
}

func ParseDpkgStatusInstalled(output string) bool {
	return strings.Contains(output, "install ok installed")
}

func FlathubEnabled() bool {
	cmd := exec.Command("flatpak", "remotes", "--columns=name")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return ParseFlatpakRemotesHasFlathub(string(output))
}

func ParseFlatpakRemotesHasFlathub(output string) bool {
	for _, line := range strings.Split(output, "\n") {
		if strings.TrimSpace(line) == "flathub" {
			return true
		}
	}
	return false
}

func BuildSetupPlan(state SystemState) SetupPlan {
	return BuildSetupPlanWithOptions(state, DefaultSetupOptions())
}

func BuildSetupPlanWithOptions(state SystemState, options SetupOptions) SetupPlan {
	if state.InSnap {
		return SetupPlan{
			Supported: true,
			Blocked:   true,
			Summary:   "Running inside snap confinement",
			Messages: []string{
				"The confined snap must prepare a host helper instead of changing the system directly.",
			},
		}
	}

	if !state.OS.IsUbuntu() {
		name := state.OS.Name
		if name == "" {
			name = "unknown Linux distribution"
		}
		return SetupPlan{
			Supported: false,
			Blocked:   true,
			Summary:   fmt.Sprintf("Unsupported system: %s", name),
			Messages: []string{
				"Stage two only supports Ubuntu and will not run apt commands on this system.",
			},
		}
	}
	if !IsSupportedUbuntuVersion(state.OS.VersionID) {
		version := state.OS.VersionID
		if version == "" {
			version = "unknown"
		}
		return SetupPlan{
			Supported: false,
			Blocked:   true,
			Summary:   fmt.Sprintf("Unsupported Ubuntu release: %s", version),
			Messages: []string{
				"Only Ubuntu 22.04, 24.04, and 26.04 are enabled for this test build.",
			},
		}
	}

	plan := SetupPlan{
		Supported: true,
		Summary:   "Ubuntu host setup plan",
		Messages: []string{
			fmt.Sprintf("Detected Ubuntu %s %s", state.OS.VersionID, state.OS.VersionCodename),
		},
	}

	if !state.HasApt {
		plan.Blocked = true
		plan.Messages = append(plan.Messages, "Cannot continue because apt was not found.")
	}
	if plan.Blocked {
		return plan
	}

	if !state.HasFlatpak {
		plan.Actions = append(plan.Actions, Action{
			Description:       "Install Flatpak",
			Command:           []string{"apt", "install", "-y", "flatpak"},
			RequiresPrivilege: true,
		})
	}
	if options.InstallAppStore {
		if plugin := AppStorePluginForDesktop(state, options); len(plugin.Packages) > 0 {
			for _, pkg := range plugin.Packages {
				if pkg.Installed {
					continue
				}
				plan.Actions = append(plan.Actions, Action{
					Description:       "Install " + pkg.Description,
					Command:           []string{"apt", "install", "-y", pkg.Name},
					RequiresPrivilege: true,
				})
			}
		} else {
			plan.Messages = append(plan.Messages, "No app-store Flatpak integration package selected for this desktop environment.")
		}
	} else {
		plan.Messages = append(plan.Messages, "Graphical app-store integration was not selected.")
	}
	if options.AddFlathub && !state.HasFlathub {
		plan.Actions = append(plan.Actions, Action{
			Description:       "Enable Flathub",
			Command:           []string{"flatpak", "remote-add", "--if-not-exists", "flathub", FlathubRemoteURL},
			RequiresPrivilege: true,
		})
	} else if !options.AddFlathub {
		plan.Messages = append(plan.Messages, "Adding Flathub was not selected.")
	}
	if !state.HasPkexec && plan.requiresPrivilege() {
		plan.Blocked = true
		plan.Messages = append(plan.Messages, "Cannot continue because pkexec was not found.")
		plan.Actions = nil
		return plan
	}
	if len(plan.Actions) == 0 {
		plan.Messages = append(plan.Messages, "Flatpak support already appears to be configured.")
	}

	return plan
}

func IsSupportedUbuntuVersion(versionID string) bool {
	return SupportedUbuntuVersions[versionID]
}

func (p SetupPlan) requiresPrivilege() bool {
	for _, action := range p.Actions {
		if action.RequiresPrivilege {
			return true
		}
	}
	return false
}

func (p SetupPlan) CanRun() bool {
	return p.Supported && !p.Blocked && len(p.Actions) > 0
}

type AppStorePlugin struct {
	Packages []AppStorePackage
}

type AppStorePackage struct {
	Name        string
	Description string
	Installed   bool
}

func DetectDesktop(getenv func(string) string) string {
	for _, key := range []string{"XDG_CURRENT_DESKTOP", "DESKTOP_SESSION"} {
		if value := strings.TrimSpace(getenv(key)); value != "" {
			return strings.ToLower(value)
		}
	}
	return ""
}

func AppStorePluginForDesktop(state SystemState, options SetupOptions) AppStorePlugin {
	desktop := strings.ToLower(state.Desktop)
	switch {
	case strings.Contains(desktop, "kde"), strings.Contains(desktop, "plasma"):
		return AppStorePlugin{
			Packages: []AppStorePackage{
				{
					Name:        "plasma-discover-backend-flatpak",
					Description: "Discover Flatpak integration",
					Installed:   state.HasKDEPlugin,
				},
			},
		}
	case strings.Contains(desktop, "gnome"), strings.Contains(desktop, "ubuntu"):
		packages := []AppStorePackage{
			{
				Name:        "gnome-software-plugin-flatpak",
				Description: "GNOME Software Flatpak integration",
				Installed:   state.HasGnomePlugin,
			},
		}
		if options.InstallGnomeSoftware {
			packages = append([]AppStorePackage{
				{
					Name:        "gnome-software",
					Description: "GNOME Software",
					Installed:   state.HasGnomeSoftware,
				},
			}, packages...)
		}
		return AppStorePlugin{Packages: packages}
	default:
		return AppStorePlugin{}
	}
}
