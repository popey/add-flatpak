package setup

import (
	"reflect"
	"testing"
)

func TestPrivilegedSetupCommandUsesOnePkexec(t *testing.T) {
	got := PrivilegedSetupCommand("/snap/add-flatpak/current/bin/add-flatpak", PrivilegedSetupOptions{
		Desktop: "ubuntu:GNOME",
		SetupOptions: SetupOptions{
			AddFlathub:           true,
			InstallAppStore:      true,
			InstallGnomeSoftware: false,
		},
	})
	want := []string{
		"pkexec",
		"/snap/add-flatpak/current/bin/add-flatpak",
		"--privileged-setup",
		"--add-flathub=true",
		"--install-app-store=true",
		"--install-gnome-software=false",
		"--desktop=ubuntu:GNOME",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected command %#v, got %#v", want, got)
	}
}

// Reproduce the empty desktop environment seen after pkexec sanitizes it.
func TestPrivilegedSetupPreservesDesktopSelection(t *testing.T) {
	for _, tc := range []struct {
		name     string
		desktop  string
		options  SetupOptions
		packages []string
	}{
		{"GNOME", "ubuntu:GNOME", DefaultSetupOptions(), []string{"gnome-software", "gnome-software-plugin-flatpak"}},
		{"KDE", "KDE", DefaultSetupOptions(), []string{"plasma-discover-backend-flatpak"}},
		{"skip GNOME Software", "gnome", SetupOptions{InstallAppStore: true}, []string{"gnome-software-plugin-flatpak"}},
		{"skip integration", "gnome", SetupOptions{InstallGnomeSoftware: true}, nil},
		{"unknown desktop", "xfce", DefaultSetupOptions(), nil},
		{"empty desktop", "", DefaultSetupOptions(), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			command := PrivilegedSetupCommand("/helper", PrivilegedSetupOptions{SetupOptions: tc.options, Desktop: tc.desktop})
			options, err := ParsePrivilegedSetupOptions(command[3:])
			if err != nil {
				t.Fatal(err)
			}
			state := SystemState{
				OS:     OSRelease{ID: "ubuntu", VersionID: "26.04"},
				HasApt: true, HasFlatpak: true, HasFlathub: true,
			}
			plan := buildPrivilegedSetupPlan(state, options)
			if plan.Blocked {
				t.Fatalf("unexpected blocked plan: %#v", plan)
			}
			var want [][]string
			for _, pkg := range tc.packages {
				want = append(want, []string{"apt", "install", "-y", pkg})
			}
			if len(want) == 0 {
				if len(plan.Actions) != 0 {
					t.Fatalf("unexpected actions: %#v", plan.Actions)
				}
				return
			}
			executor := &fakeExecutor{}
			if _, err := RunPlanDirect(plan, executor); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(executor.commands, want) {
				t.Fatalf("got %#v, want %#v", executor.commands, want)
			}
		})
	}
}

func TestPrivilegedSetupStillChecksHost(t *testing.T) {
	options := PrivilegedSetupOptions{SetupOptions: DefaultSetupOptions(), Desktop: "ubuntu:GNOME"}
	for _, state := range []SystemState{
		{InSnap: true, OS: OSRelease{ID: "ubuntu", VersionID: "26.04"}, HasApt: true},
		{OS: OSRelease{ID: "fedora"}, HasApt: true},
		{OS: OSRelease{ID: "ubuntu", VersionID: "20.04"}, HasApt: true},
		{OS: OSRelease{ID: "ubuntu", VersionID: "26.04"}},
	} {
		plan := buildPrivilegedSetupPlan(state, options)
		if !plan.Blocked || len(plan.Actions) != 0 {
			t.Fatalf("expected blocked host: %#v", plan)
		}
	}
}

func TestParsePrivilegedSetupOptionsRejectsInvalidArguments(t *testing.T) {
	for _, arg := range []string{"--desktop", "--add-flathub=invalid", "--unknown=true"} {
		if _, err := ParsePrivilegedSetupOptions([]string{arg}); err == nil {
			t.Errorf("accepted %q", arg)
		}
	}
}
