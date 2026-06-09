package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/popey/add-flatpak/internal/setup"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == setup.PrivilegedSetupFlag {
		os.Exit(runPrivilegedSetupCLI(os.Args[2:]))
	}

	application := app.New()
	window := application.NewWindow("Add Flatpak Support")

	statusLabel := widget.NewLabel("Status: checking system")
	details := widget.NewLabel("")
	details.Wrapping = fyne.TextWrapWord
	detailsScroll := container.NewScroll(details)
	detailsScroll.SetMinSize(fyne.NewSize(640, 260))
	confirmCheck := widget.NewCheck("I have reviewed the planned changes", nil)
	confirmCheck.Disable()
	runButton := widget.NewButton("Run Setup", nil)
	runButton.Disable()
	flathubCheck := widget.NewCheck("Add Flathub", nil)
	flathubCheck.SetChecked(true)
	appStoreCheck := widget.NewCheck("Install graphical app-store integration", nil)
	appStoreCheck.SetChecked(true)
	gnomeSoftwareCheck := widget.NewCheck("Install GNOME Software if needed", nil)
	gnomeSoftwareCheck.SetChecked(true)
	var checkButton *widget.Button
	var exportButton *widget.Button
	var cleanupButton *widget.Button

	var currentPlan setup.SetupPlan
	currentOptions := setup.DefaultSetupOptions()

	refreshRunState := func() {
		if currentPlan.CanRun() && confirmCheck.Checked {
			runButton.Enable()
			return
		}
		runButton.Disable()
	}
	confirmCheck.OnChanged = func(bool) {
		refreshRunState()
	}
	updateOptions := func() {
		currentOptions = setup.SetupOptions{
			AddFlathub:           flathubCheck.Checked,
			InstallAppStore:      appStoreCheck.Checked,
			InstallGnomeSoftware: appStoreCheck.Checked && gnomeSoftwareCheck.Checked,
		}
	}

	runCheck := func() setup.SetupPlan {
		updateOptions()
		state := setup.DetectSystemState()
		plan := setup.BuildSetupPlanWithOptions(state, currentOptions)
		currentPlan = plan
		statusLabel.SetText("Status: " + plan.Summary)
		details.SetText(renderSetupPlan(plan))

		if state.InSnap {
			checkButton.Hide()
			exportButton.Show()
			flathubCheck.Hide()
			appStoreCheck.Hide()
			gnomeSoftwareCheck.Hide()
			confirmCheck.Hide()
			runButton.Hide()
			cleanupButton.Hide()
		} else {
			checkButton.Show()
			exportButton.Hide()
			flathubCheck.Show()
			appStoreCheck.Show()
			gnomeSoftwareCheck.Show()
			if appStoreCheck.Checked {
				gnomeSoftwareCheck.Enable()
			} else {
				gnomeSoftwareCheck.Disable()
			}
			confirmCheck.Show()
			runButton.Show()
			cleanupButton.Hide()
			if plan.CanRun() {
				confirmCheck.Enable()
			} else {
				confirmCheck.SetChecked(false)
				confirmCheck.Disable()
			}
		}
		refreshRunState()
		return plan
	}

	checkButton = widget.NewButton("Refresh Setup Plan", func() {
		runCheck()
	})
	flathubCheck.OnChanged = func(bool) {
		runCheck()
	}
	appStoreCheck.OnChanged = func(bool) {
		runCheck()
	}
	gnomeSoftwareCheck.OnChanged = func(bool) {
		runCheck()
	}

	exportButton = widget.NewButton("Prepare Helper", func() {
		plan := runCheck()
		if plan.Summary != "Running inside snap confinement" {
			details.SetText(renderSetupPlan(plan) + "\n\nThis helper export step is only needed when running inside the snap.")
			return
		}
		result, err := setup.ExportCurrentExecutable()
		if err != nil {
			statusLabel.SetText("Status: could not prepare helper")
			details.SetText(renderSetupPlan(plan) + "\n\nError: " + err.Error())
			return
		}
		statusLabel.SetText("Status: helper prepared")
		nextStep := "\n\nDesktop launcher created at:\n" + result.LauncherPath + "\n\nOpen Add Flatpak from your Desktop to continue."
		handoffMessage := "Initial setup will now exit.\n\nLaunch the Enable Flatpak icon on your Desktop to continue."
		if !result.Trusted {
			nextStep += "\n\nIf your desktop says the launcher is untrusted, right-click it and choose Allow Launching."
			handoffMessage += "\n\nIf your desktop says the launcher is untrusted, right-click it and choose Allow Launching."
		}
		details.SetText(renderSetupPlan(plan) + nextStep)
		handoffDialog := dialog.NewInformation(
			"Stage 1 complete",
			handoffMessage,
			window,
		)
		handoffDialog.SetOnClosed(func() {
			application.Quit()
		})
		handoffDialog.Show()
	})

	runButton.OnTapped = func() {
		confirmCheck.Disable()
		runButton.Disable()
		statusLabel.SetText("Status: running setup")
		plan := currentPlan
		options := currentOptions
		go func() {
			executable, exeErr := os.Executable()
			if exeErr != nil {
				statusLabel.SetText("Status: setup failed")
				details.SetText(renderSetupPlan(plan) + "\n\nError: could not locate setup helper: " + exeErr.Error())
				confirmCheck.Enable()
				refreshRunState()
				return
			}
			command := setup.PrivilegedSetupCommand(executable, options)
			runOutput := setup.OSCommandExecutor{}.Execute(command)
			output := renderSetupPlan(plan) + "\n\n$ " + strings.Join(command, " ") + "\n"
			if runOutput.Stdout != "" {
				output += runOutput.Stdout
				if !strings.HasSuffix(runOutput.Stdout, "\n") {
					output += "\n"
				}
			}
			if runOutput.Stderr != "" {
				output += runOutput.Stderr
				if !strings.HasSuffix(runOutput.Stderr, "\n") {
					output += "\n"
				}
			}
			if runOutput.Err != nil {
				statusLabel.SetText("Status: setup failed")
				details.SetText(output + "Error: " + runOutput.Err.Error())
				confirmCheck.Enable()
				refreshRunState()
				return
			}
			validation := setup.RenderValidationChecks(setup.ValidateSystemStateWithOptions(setup.DetectSystemState(), options))
			statusLabel.SetText("Status: setup completed")
			details.SetText(output + "\n\n" + validation + "\n\nYou can now remove the setup helper.")
			cleanupButton.Show()
		}()
	}

	cleanupButton = widget.NewButton("Remove Setup Helper", func() {
		confirm := dialog.NewConfirm(
			"Remove setup helper?",
			"This will remove the Desktop launcher and then run:\n\npkexec snap remove add-flatpak --purge",
			func(remove bool) {
				if !remove {
					return
				}
				cleanupButton.Disable()
				statusLabel.SetText("Status: removing setup helper")
				go func() {
					result, err := setup.CleanupSetupArtifacts(setup.OSCommandExecutor{})
					output := setup.RenderRunResult(result)
					if err != nil {
						statusLabel.SetText("Status: cleanup failed")
						details.SetText(output)
						cleanupButton.Enable()
						return
					}
					statusLabel.SetText("Status: cleanup completed")
					details.SetText(output)
					completed := dialog.NewInformation(
						"Setup helper removed",
						"Add Flatpak has removed its Desktop launcher and snap package.\n\nThis window will now close.",
						window,
					)
					completed.SetOnClosed(func() {
						application.Quit()
					})
					completed.Show()
				}()
			},
			window,
		)
		confirm.SetConfirmText("Remove")
		confirm.Show()
	})
	cleanupButton.Hide()

	content := container.NewVBox(
		widget.NewLabel("This application will add Flatpak support to your system."),
		checkButton,
		exportButton,
		flathubCheck,
		appStoreCheck,
		gnomeSoftwareCheck,
		confirmCheck,
		runButton,
		cleanupButton,
		statusLabel,
		detailsScroll,
	)

	window.SetContent(content)
	runCheck()
	window.ShowAndRun()
}

func runPrivilegedSetupCLI(args []string) int {
	if os.Geteuid() != 0 {
		fmt.Fprintln(os.Stderr, "privileged setup must run as root")
		return 1
	}
	options, err := parsePrivilegedSetupOptions(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	plan, result, err := setup.RunPrivilegedSetup(options, setup.OSCommandExecutor{})
	fmt.Println(renderSetupPlan(plan))
	if len(result.Results) > 0 {
		fmt.Println()
		fmt.Println(setup.RenderRunResult(result))
	}
	if err != nil {
		return 1
	}
	return 0
}

func parsePrivilegedSetupOptions(args []string) (setup.SetupOptions, error) {
	options := setup.DefaultSetupOptions()
	for _, arg := range args {
		key, value, ok := strings.Cut(arg, "=")
		if !ok {
			return options, fmt.Errorf("invalid option %q", arg)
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

func renderSetupPlan(plan setup.SetupPlan) string {
	var b strings.Builder
	for _, message := range plan.Messages {
		b.WriteString(message)
		b.WriteString("\n")
	}
	if len(plan.Actions) == 0 {
		return strings.TrimSpace(b.String())
	}
	b.WriteString("\nPlanned commands:\n")
	for _, action := range plan.Actions {
		b.WriteString("- ")
		b.WriteString(action.Description)
		b.WriteString(":\n  ")
		b.WriteString(action.CommandString())
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}
