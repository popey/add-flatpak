# Host setup regression testing

Use disposable desktop VMs or snapshots. Setup installs system packages and adds a system-wide Flathub remote. Restore the snapshot between scenarios so existing packages do not hide a failure.

## Automated checks

```bash
go test -race ./...
go vet ./...
go build -o add-flatpak .
snapcraft --use-lxd
review-tools.snap-review add-flatpak_0.1.0_amd64.snap
```

The snap must be built with `base: core22`; a binary built directly on a newer development host is not an Ubuntu 22.04 compatibility test.

The privileged setup tests cover the command-line handoff with an empty root desktop environment, GNOME and KDE package selection, skipped options, and unsupported hosts. CI builds and tests on Ubuntu 22.04 and 24.04. These checks do not replace testing a graphical desktop or the administrator password prompt.

## Manual checks before merging or releasing

Record the snap's SHA-256, Ubuntu version, desktop environment, and result for each scenario. Do not run the reset script on your everyday workstation.

### Ubuntu 22.04 GNOME: exported helper compatibility (#4)

1. Install the test snap using `sudo snap install --dangerous ./add-flatpak_0.1.0_amd64.snap`. If Add Flatpak is already installed, use `sudo snap refresh --dangerous ./add-flatpak_0.1.0_amd64.snap` instead.
2. Run `snap run add-flatpak`, click **Prepare Helper**, and close the initial setup window.
3. Launch **Enable Flatpak** from the Desktop, using **Allow Launching** if required.
4. Confirm the host setup window opens without a GLIBC or shared-library error.
5. If it fails, run `/snap/add-flatpak/current/bin/add-flatpak` in a terminal and save the output. Also save `ldd /snap/add-flatpak/current/bin/add-flatpak`.

### Ubuntu 26.04 GNOME: install GNOME Software (#1)

Repeat on Ubuntu 22.04 and 24.04 where available.

1. Start with Flatpak, GNOME Software, and its Flatpak plugin absent. Install the test snap and prepare the Desktop helper as above.
2. Leave all three setup options selected. Confirm the displayed plan includes both `gnome-software` and `gnome-software-plugin-flatpak`.
3. Review the plan, click **Run Setup**, and enter the administrator password. Expect one password prompt for setup.
4. Confirm the privileged command output includes `--desktop=ubuntu:gnome` (or the equivalent detected GNOME desktop), and that both GNOME packages are installed.
5. Confirm every validation check says **OK**. Independently verify:

   ```bash
   dpkg-query -W -f='${Package}: ${Status}\n' flatpak gnome-software gnome-software-plugin-flatpak
   flatpak remotes --system
   ```

6. Open GNOME Software and confirm Flathub applications are available. Log out and back in if the desktop session needs refreshing.
7. Refresh the setup plan; it should have no remaining actions.

### Options, cancellation, KDE, and cleanup

- On a fresh snapshot, deselect app-store integration. The plan and privileged output must omit both GNOME packages.
- Deselect Flathub and confirm setup does not add the remote.
- Cancel the administrator password prompt. Expect a setup failure with no packages installed; retry should remain possible.
- On Kubuntu, confirm setup installs `plasma-discover-backend-flatpak` and does not explicitly request GNOME Software.
- After successful setup, use **Remove Setup Helper**. Expect a separate password prompt, removal of the Desktop launcher and snap, and preservation of Flatpak, Flathub, and GNOME Software.

Unchecking **Install GNOME Software if needed** omits the explicit request for that package; apt may still install it as a dependency of the selected plugin.

Keep the PR in draft until the desktop checks are recorded. Publish a new snap only after the manual results have been reviewed.
