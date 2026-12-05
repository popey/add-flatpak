package setup

import (
	"fmt"
	"strconv"
	"strings"
)

const PrivilegedSetupFlag = "--privileged-setup"

type PrivilegedSetupOptions struct {
	SetupOptions
	Desktop string
}

func PrivilegedSetupCommand(executable string, options PrivilegedSetupOptions) []string {
	return []string{
		"pkexec",
		executable,
		PrivilegedSetupFlag,
		boolArg("--add-flathub", options.AddFlathub),
		boolArg("--install-app-store", options.InstallAppStore),
		boolArg("--install-gnome-software", options.InstallGnomeSoftware),
		"--desktop=" + options.Desktop,
	}
}

func boolArg(name string, value bool) string {
	if value {
		return name + "=true"
	}
	return name + "=false"
}

func ParsePrivilegedSetupOptions(args []string) (PrivilegedSetupOptions, error) {
	options := PrivilegedSetupOptions{SetupOptions: DefaultSetupOptions()}
	for _, arg := range args {
		key, value, ok := strings.Cut(arg, "=")
		if !ok {
			return options, fmt.Errorf("invalid option %q", arg)
		}
		if key == "--desktop" {
			options.Desktop = value
			continue
		}
		enabled, err := strconv.ParseBool(value)
		if err != nil {
			return options, fmt.Errorf("invalid value for %s: %s", key, value)
		}
		switch key {
		case "--add-flathub":
			options.AddFlathub = enabled
		case "--install-app-store":
			options.InstallAppStore = enabled
		case "--install-gnome-software":
			options.InstallGnomeSoftware = enabled
		default:
			return options, fmt.Errorf("unknown option %q", key)
		}
	}
	if !options.InstallAppStore {
		options.InstallGnomeSoftware = false
	}
	return options, nil
}

func buildPrivilegedSetupPlan(state SystemState, options PrivilegedSetupOptions) SetupPlan {
	// pkexec strips the user's desktop environment. Carry only the desktop
	// selection across the boundary; detect OS and installed packages as root.
	state.Desktop = options.Desktop
	state.HasPkexec = true
	return BuildSetupPlanWithOptions(state, options.SetupOptions)
}

func RunPrivilegedSetup(options PrivilegedSetupOptions, executor CommandExecutor) (SetupPlan, RunResult, error) {
	plan := buildPrivilegedSetupPlan(DetectSystemState(), options)
	if !plan.CanRun() {
		return plan, RunResult{}, fmt.Errorf("privileged setup plan is not runnable: %s", plan.Summary)
	}
	result, err := RunPlanDirect(plan, executor)
	return plan, result, err
}
