package setup

import "testing"

func TestParseOSReleaseUbuntu(t *testing.T) {
	osr := ParseOSRelease(`NAME="Ubuntu"
ID=ubuntu
VERSION_ID="24.04"
VERSION_CODENAME=noble
UBUNTU_CODENAME=noble
`)

	if !osr.IsUbuntu() {
		t.Fatalf("expected Ubuntu to be supported")
	}
	if osr.VersionID != "24.04" || osr.VersionCodename != "noble" {
		t.Fatalf("unexpected release: %#v", osr)
	}
}

func TestParseOSReleaseFedoraIsNotUbuntu(t *testing.T) {
	osr := ParseOSRelease(`NAME="Fedora Linux"
ID=fedora
ID_LIKE="rhel fedora"
`)

	if osr.IsUbuntu() {
		t.Fatalf("expected Fedora not to be treated as Ubuntu")
	}
}

func TestBuildSetupPlanBlocksInsideSnap(t *testing.T) {
	plan := BuildSetupPlan(SystemState{
		InSnap: true,
		OS:     OSRelease{ID: "ubuntu"},
	})

	if !plan.Blocked || len(plan.Actions) != 0 {
		t.Fatalf("snap-confined plan should be blocked with no actions: %#v", plan)
	}
}

func TestBuildSetupPlanBlocksNonUbuntu(t *testing.T) {
	plan := BuildSetupPlan(SystemState{
		OS:        OSRelease{ID: "fedora", Name: "Fedora Linux"},
		HasApt:    true,
		HasPkexec: true,
	})

	if plan.Supported || !plan.Blocked || len(plan.Actions) != 0 {
		t.Fatalf("non-Ubuntu plan should be unsupported and blocked: %#v", plan)
	}
}

func TestBuildSetupPlanBlocksUnsupportedUbuntuVersion(t *testing.T) {
	plan := BuildSetupPlan(SystemState{
		OS:        OSRelease{ID: "ubuntu", VersionID: "20.04", VersionCodename: "focal"},
		Desktop:   "ubuntu:GNOME",
		HasApt:    true,
		HasPkexec: true,
	})

	if plan.Supported || !plan.Blocked || len(plan.Actions) != 0 {
		t.Fatalf("unsupported Ubuntu release should be blocked: %#v", plan)
	}
}

func TestBuildSetupPlanCreatesMissingActions(t *testing.T) {
	plan := BuildSetupPlan(SystemState{
		OS:               OSRelease{ID: "ubuntu", VersionID: "24.04", VersionCodename: "noble"},
		Desktop:          "ubuntu:GNOME",
		HasApt:           true,
		HasPkexec:        true,
		HasFlatpak:       false,
		HasGnomeSoftware: false,
		HasGnomePlugin:   false,
		HasFlathub:       false,
	})

	if plan.Blocked {
		t.Fatalf("Ubuntu plan should not be blocked: %#v", plan)
	}
	if len(plan.Actions) != 4 {
		t.Fatalf("expected 4 setup actions, got %d: %#v", len(plan.Actions), plan.Actions)
	}
}

func TestBuildSetupPlanNoActionsWhenConfigured(t *testing.T) {
	plan := BuildSetupPlan(SystemState{
		OS:               OSRelease{ID: "ubuntu", VersionID: "24.04", VersionCodename: "noble"},
		Desktop:          "ubuntu:GNOME",
		HasApt:           true,
		HasPkexec:        true,
		HasFlatpak:       true,
		HasGnomeSoftware: true,
		HasGnomePlugin:   true,
		HasFlathub:       true,
	})

	if plan.Blocked || len(plan.Actions) != 0 {
		t.Fatalf("configured system should not need actions: %#v", plan)
	}
	if plan.CanRun() {
		t.Fatalf("configured system with no actions should not be runnable")
	}
}

func TestBuildSetupPlanBlocksMissingPkexecWhenPrivilegeNeeded(t *testing.T) {
	plan := BuildSetupPlan(SystemState{
		OS:             OSRelease{ID: "ubuntu", VersionID: "24.04", VersionCodename: "noble"},
		Desktop:        "ubuntu:GNOME",
		HasApt:         true,
		HasPkexec:      false,
		HasFlatpak:     false,
		HasGnomePlugin: true,
		HasFlathub:     true,
	})

	if !plan.Blocked || len(plan.Actions) != 0 {
		t.Fatalf("missing pkexec should block privileged actions: %#v", plan)
	}
}

func TestActionExecutionCommandUsesPkexecForPrivilege(t *testing.T) {
	action := Action{
		Description:       "Install Flatpak",
		Command:           []string{"apt", "install", "-y", "flatpak"},
		RequiresPrivilege: true,
	}

	got := action.ExecutionCommandString()
	want := "pkexec apt install -y flatpak"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestActionExecutionCommandLeavesUnprivilegedCommandAlone(t *testing.T) {
	action := Action{
		Description: "Check Flatpak",
		Command:     []string{"flatpak", "--version"},
	}

	got := action.ExecutionCommandString()
	want := "flatpak --version"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestSetupPlanCanRun(t *testing.T) {
	plan := BuildSetupPlan(SystemState{
		OS:             OSRelease{ID: "ubuntu", VersionID: "24.04", VersionCodename: "noble"},
		Desktop:        "ubuntu:GNOME",
		HasApt:         true,
		HasPkexec:      true,
		HasFlatpak:     false,
		HasGnomePlugin: true,
		HasFlathub:     true,
	})

	if !plan.CanRun() {
		t.Fatalf("expected runnable plan: %#v", plan)
	}
}

func TestBuildSetupPlanUsesKDEIntegrationOnPlasma(t *testing.T) {
	plan := BuildSetupPlan(SystemState{
		OS:           OSRelease{ID: "ubuntu", VersionID: "24.04", VersionCodename: "noble"},
		Desktop:      "KDE",
		HasApt:       true,
		HasPkexec:    true,
		HasFlatpak:   true,
		HasKDEPlugin: false,
		HasFlathub:   true,
	})

	if len(plan.Actions) != 1 {
		t.Fatalf("expected one action, got %#v", plan.Actions)
	}
	got := plan.Actions[0].ExecutionCommandString()
	want := "pkexec apt install -y plasma-discover-backend-flatpak"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestBuildSetupPlanCanSkipFlathub(t *testing.T) {
	plan := BuildSetupPlanWithOptions(SystemState{
		OS:               OSRelease{ID: "ubuntu", VersionID: "24.04", VersionCodename: "noble"},
		Desktop:          "ubuntu:GNOME",
		HasApt:           true,
		HasPkexec:        true,
		HasFlatpak:       true,
		HasGnomeSoftware: true,
		HasGnomePlugin:   true,
		HasFlathub:       false,
	}, SetupOptions{
		AddFlathub:           false,
		InstallAppStore:      true,
		InstallGnomeSoftware: true,
	})

	if len(plan.Actions) != 0 {
		t.Fatalf("expected no actions when Flathub is skipped, got %#v", plan.Actions)
	}
}

func TestBuildSetupPlanCanSkipAppStoreIntegration(t *testing.T) {
	plan := BuildSetupPlanWithOptions(SystemState{
		OS:               OSRelease{ID: "ubuntu", VersionID: "24.04", VersionCodename: "noble"},
		Desktop:          "ubuntu:GNOME",
		HasApt:           true,
		HasPkexec:        true,
		HasFlatpak:       true,
		HasGnomeSoftware: false,
		HasGnomePlugin:   false,
		HasFlathub:       true,
	}, SetupOptions{
		AddFlathub:           true,
		InstallAppStore:      false,
		InstallGnomeSoftware: false,
	})

	if len(plan.Actions) != 0 {
		t.Fatalf("expected no app-store actions when skipped, got %#v", plan.Actions)
	}
}

func TestBuildSetupPlanIncludesGnomeSoftwareWhenSelected(t *testing.T) {
	plan := BuildSetupPlanWithOptions(SystemState{
		OS:               OSRelease{ID: "ubuntu", VersionID: "24.04", VersionCodename: "noble"},
		Desktop:          "ubuntu:GNOME",
		HasApt:           true,
		HasPkexec:        true,
		HasFlatpak:       true,
		HasGnomeSoftware: false,
		HasGnomePlugin:   false,
		HasFlathub:       true,
	}, DefaultSetupOptions())

	if len(plan.Actions) != 2 {
		t.Fatalf("expected gnome-software and plugin actions, got %#v", plan.Actions)
	}
	if got := plan.Actions[0].ExecutionCommandString(); got != "pkexec apt install -y gnome-software" {
		t.Fatalf("unexpected first action %q", got)
	}
}

func TestBuildSetupPlanSkipsUnknownDesktopIntegration(t *testing.T) {
	plan := BuildSetupPlan(SystemState{
		OS:         OSRelease{ID: "ubuntu", VersionID: "24.04", VersionCodename: "noble"},
		Desktop:    "xfce",
		HasApt:     true,
		HasPkexec:  true,
		HasFlatpak: true,
		HasFlathub: true,
	})

	if len(plan.Actions) != 0 {
		t.Fatalf("expected no actions, got %#v", plan.Actions)
	}
}

func TestDetectDesktop(t *testing.T) {
	desktop := DetectDesktop(func(key string) string {
		if key == "XDG_CURRENT_DESKTOP" {
			return "ubuntu:GNOME"
		}
		return ""
	})

	if desktop != "ubuntu:gnome" {
		t.Fatalf("expected normalized desktop, got %q", desktop)
	}
}

func TestIsSupportedUbuntuVersion(t *testing.T) {
	for _, version := range []string{"22.04", "24.04", "26.04"} {
		if !IsSupportedUbuntuVersion(version) {
			t.Fatalf("expected %s to be supported", version)
		}
	}
	if IsSupportedUbuntuVersion("20.04") {
		t.Fatalf("expected 20.04 to be unsupported")
	}
}

func TestParseDpkgStatusInstalled(t *testing.T) {
	if !ParseDpkgStatusInstalled("install ok installed") {
		t.Fatalf("expected installed status")
	}
	if ParseDpkgStatusInstalled("deinstall ok config-files") {
		t.Fatalf("expected deinstalled status to be false")
	}
}

func TestParseFlatpakRemotesHasFlathub(t *testing.T) {
	if !ParseFlatpakRemotesHasFlathub("Name\nflathub\nother\n") {
		t.Fatalf("expected flathub remote")
	}
	if ParseFlatpakRemotesHasFlathub("flathub-beta\n") {
		t.Fatalf("expected only exact flathub match")
	}
}
