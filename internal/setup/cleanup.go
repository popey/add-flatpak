package setup

import (
	"fmt"
	"os"
	"path/filepath"
)

func CleanupSetupArtifacts(executor CommandExecutor) (RunResult, error) {
	if err := RemoveExportedLaunchers(); err != nil {
		return RunResult{}, err
	}
	return RunCleanupPlan(executor)
}

func RemoveExportedLaunchers() error {
	desktop, err := DesktopExportDir(HostHomeFromEnv(os.Getenv))
	if err != nil {
		return err
	}
	for _, name := range []string{ExportedLauncherName, LegacyExportedLauncherName, ExportedHelperName} {
		if err := removeIfExists(filepath.Join(desktop, name)); err != nil {
			return err
		}
	}
	return nil
}

func removeIfExists(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("could not remove %s: %w", path, err)
	}
	return nil
}

func CleanupPlan() SetupPlan {
	return SetupPlan{
		Supported: true,
		Summary:   "Cleanup setup helper",
		Actions: []Action{
			{
				Description:       "Remove Add Flatpak snap",
				Command:           []string{"snap", "remove", "add-flatpak", "--purge"},
				RequiresPrivilege: true,
			},
		},
	}
}

func RunCleanupPlan(executor CommandExecutor) (RunResult, error) {
	return RunPlan(CleanupPlan(), executor)
}
