package setup

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

type CommandExecutor interface {
	Execute(command []string) CommandOutput
}

type CommandOutput struct {
	Stdout string
	Stderr string
	Err    error
}

type ActionResult struct {
	Action  Action
	Command []string
	Output  CommandOutput
}

func (r ActionResult) Succeeded() bool {
	return r.Output.Err == nil
}

type RunResult struct {
	Results []ActionResult
}

func (r RunResult) Succeeded() bool {
	if len(r.Results) == 0 {
		return false
	}
	for _, result := range r.Results {
		if !result.Succeeded() {
			return false
		}
	}
	return true
}

type OSCommandExecutor struct{}

func (OSCommandExecutor) Execute(command []string) CommandOutput {
	if len(command) == 0 {
		return CommandOutput{Err: fmt.Errorf("empty command")}
	}
	cmd := exec.Command(command[0], command[1:]...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return CommandOutput{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
		Err:    err,
	}
}

func RunPlan(plan SetupPlan, executor CommandExecutor) (RunResult, error) {
	return runPlan(plan, executor, true)
}

func RunPlanDirect(plan SetupPlan, executor CommandExecutor) (RunResult, error) {
	return runPlan(plan, executor, false)
}

func runPlan(plan SetupPlan, executor CommandExecutor, usePrivilegeWrapper bool) (RunResult, error) {
	if !plan.CanRun() {
		return RunResult{}, fmt.Errorf("setup plan is not runnable")
	}
	var run RunResult
	for _, action := range plan.Actions {
		command := action.Command
		if usePrivilegeWrapper {
			command = action.ExecutionCommand()
		}
		output := executor.Execute(command)
		result := ActionResult{
			Action:  action,
			Command: command,
			Output:  output,
		}
		run.Results = append(run.Results, result)
		if output.Err != nil {
			return run, output.Err
		}
	}
	return run, nil
}

func RenderRunResult(result RunResult) string {
	var b strings.Builder
	for _, actionResult := range result.Results {
		b.WriteString("\n")
		b.WriteString(actionResult.Action.Description)
		b.WriteString("\n")
		b.WriteString("$ ")
		b.WriteString(strings.Join(actionResult.Command, " "))
		b.WriteString("\n")
		if actionResult.Output.Stdout != "" {
			b.WriteString(actionResult.Output.Stdout)
			if !strings.HasSuffix(actionResult.Output.Stdout, "\n") {
				b.WriteString("\n")
			}
		}
		if actionResult.Output.Stderr != "" {
			b.WriteString(actionResult.Output.Stderr)
			if !strings.HasSuffix(actionResult.Output.Stderr, "\n") {
				b.WriteString("\n")
			}
		}
		if actionResult.Output.Err != nil {
			b.WriteString("Error: ")
			b.WriteString(actionResult.Output.Err.Error())
			b.WriteString("\n")
			break
		}
		b.WriteString("OK\n")
	}
	if advice := RenderRecoveryAdvice(result); advice != "" {
		b.WriteString("\n")
		b.WriteString(advice)
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

func RenderRecoveryAdvice(result RunResult) string {
	if result.Succeeded() || len(result.Results) == 0 {
		return ""
	}
	var completed []string
	var failed string
	for _, actionResult := range result.Results {
		if actionResult.Succeeded() {
			completed = append(completed, actionResult.Action.Description)
			continue
		}
		failed = actionResult.Action.Description
		break
	}
	if failed == "" {
		return ""
	}
	if len(completed) == 0 {
		return "Recovery: no setup step completed. You can retry after resolving the error above."
	}
	return "Recovery: these earlier steps may already be complete: " + strings.Join(completed, ", ") + ". The setup actions are safe to retry after resolving the failed step: " + failed + "."
}
