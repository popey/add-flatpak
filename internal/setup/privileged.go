package setup

import "fmt"

const PrivilegedSetupFlag = "--privileged-setup"

func PrivilegedSetupCommand(executable string, options SetupOptions) []string {
	return []string{
		"pkexec",
		executable,
		PrivilegedSetupFlag,
		boolArg("--add-flathub", options.AddFlathub),
		boolArg("--install-app-store", options.InstallAppStore),
		boolArg("--install-gnome-software", options.InstallGnomeSoftware),
	}
}

func boolArg(name string, value bool) string {
	if value {
		return name + "=true"
	}
	return name + "=false"
}

func RunPrivilegedSetup(options SetupOptions, executor CommandExecutor) (SetupPlan, RunResult, error) {
	state := DetectSystemState()
	state.HasPkexec = true
	plan := BuildSetupPlanWithOptions(state, options)
	if !plan.CanRun() {
		return plan, RunResult{}, fmt.Errorf("privileged setup plan is not runnable: %s", plan.Summary)
	}
	result, err := RunPlanDirect(plan, executor)
	return plan, result, err
}
