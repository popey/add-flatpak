package setup

import (
	"reflect"
	"testing"
)

func TestCleanupPlanRemovesSnapWithPkexec(t *testing.T) {
	plan := CleanupPlan()
	if !plan.CanRun() {
		t.Fatalf("cleanup plan should be runnable: %#v", plan)
	}
	got := plan.Actions[0].ExecutionCommand()
	want := []string{"pkexec", "snap", "remove", "add-flatpak", "--purge"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected cleanup command %#v, got %#v", want, got)
	}
}

func TestRunCleanupPlan(t *testing.T) {
	executor := &fakeExecutor{}
	result, err := RunCleanupPlan(executor)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Succeeded() {
		t.Fatalf("expected successful cleanup result: %#v", result)
	}
	want := [][]string{{"pkexec", "snap", "remove", "add-flatpak", "--purge"}}
	if !reflect.DeepEqual(executor.commands, want) {
		t.Fatalf("expected commands %#v, got %#v", want, executor.commands)
	}
}
