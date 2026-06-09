package setup

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

type fakeExecutor struct {
	outputs  []CommandOutput
	commands [][]string
}

func (f *fakeExecutor) Execute(command []string) CommandOutput {
	f.commands = append(f.commands, command)
	if len(f.outputs) == 0 {
		return CommandOutput{}
	}
	output := f.outputs[0]
	f.outputs = f.outputs[1:]
	return output
}

func TestRunPlanRunsActionsSequentially(t *testing.T) {
	plan := SetupPlan{
		Supported: true,
		Actions: []Action{
			{Description: "one", Command: []string{"apt", "install", "-y", "flatpak"}, RequiresPrivilege: true},
			{Description: "two", Command: []string{"flatpak", "--version"}},
		},
	}
	executor := &fakeExecutor{
		outputs: []CommandOutput{
			{Stdout: "installed\n"},
			{Stdout: "flatpak 1.0\n"},
		},
	}

	result, err := RunPlan(plan, executor)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Succeeded() {
		t.Fatalf("expected successful run: %#v", result)
	}
	want := [][]string{
		{"pkexec", "apt", "install", "-y", "flatpak"},
		{"flatpak", "--version"},
	}
	if !reflect.DeepEqual(executor.commands, want) {
		t.Fatalf("expected commands %#v, got %#v", want, executor.commands)
	}
}

func TestRunPlanDirectDoesNotWrapPrivilegedActions(t *testing.T) {
	plan := SetupPlan{
		Supported: true,
		Actions: []Action{
			{Description: "one", Command: []string{"apt", "install", "-y", "flatpak"}, RequiresPrivilege: true},
		},
	}
	executor := &fakeExecutor{}

	result, err := RunPlanDirect(plan, executor)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Succeeded() {
		t.Fatalf("expected successful run: %#v", result)
	}
	want := [][]string{{"apt", "install", "-y", "flatpak"}}
	if !reflect.DeepEqual(executor.commands, want) {
		t.Fatalf("expected commands %#v, got %#v", want, executor.commands)
	}
}

func TestRunPlanStopsOnFailure(t *testing.T) {
	boom := errors.New("cancelled")
	plan := SetupPlan{
		Supported: true,
		Actions: []Action{
			{Description: "one", Command: []string{"apt", "install", "-y", "flatpak"}, RequiresPrivilege: true},
			{Description: "two", Command: []string{"flatpak", "--version"}},
		},
	}
	executor := &fakeExecutor{
		outputs: []CommandOutput{
			{Stderr: "authentication failed\n", Err: boom},
			{Stdout: "should not run\n"},
		},
	}

	result, err := RunPlan(plan, executor)
	if !errors.Is(err, boom) {
		t.Fatalf("expected failure %v, got %v", boom, err)
	}
	if result.Succeeded() {
		t.Fatalf("failed run should not succeed")
	}
	if len(executor.commands) != 1 {
		t.Fatalf("expected one command, got %#v", executor.commands)
	}
}

func TestRunPlanRejectsNonRunnablePlan(t *testing.T) {
	_, err := RunPlan(SetupPlan{}, &fakeExecutor{})
	if err == nil {
		t.Fatalf("expected non-runnable plan error")
	}
}

func TestRenderRunResultIncludesOutputAndErrors(t *testing.T) {
	result := RunResult{
		Results: []ActionResult{
			{
				Action:  Action{Description: "Install Flatpak"},
				Command: []string{"pkexec", "apt", "install", "-y", "flatpak"},
				Output:  CommandOutput{Stderr: "authentication failed", Err: errors.New("exit status 126")},
			},
		},
	}

	rendered := RenderRunResult(result)
	for _, want := range []string{"Install Flatpak", "pkexec apt install -y flatpak", "authentication failed", "exit status 126"} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("expected %q in rendered result %q", want, rendered)
		}
	}
}

func TestRenderRunResultIncludesRecoveryAdviceForPartialSuccess(t *testing.T) {
	result := RunResult{
		Results: []ActionResult{
			{
				Action:  Action{Description: "Install Flatpak"},
				Command: []string{"pkexec", "apt", "install", "-y", "flatpak"},
				Output:  CommandOutput{Stdout: "installed"},
			},
			{
				Action:  Action{Description: "Enable Flathub"},
				Command: []string{"pkexec", "flatpak", "remote-add", "flathub"},
				Output:  CommandOutput{Stderr: "network failed", Err: errors.New("exit status 1")},
			},
		},
	}

	rendered := RenderRunResult(result)
	for _, want := range []string{"Recovery:", "Install Flatpak", "safe to retry", "Enable Flathub"} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("expected %q in rendered result %q", want, rendered)
		}
	}
}
