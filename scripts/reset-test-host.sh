#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'EOF'
Usage: scripts/reset-test-host.sh --yes [--include-gnome-software]

Reset this machine after add-flatpak end-to-end testing.

This script removes:
  - Flathub Flatpak remotes, if flatpak is currently available
  - flatpak
  - gnome-software-plugin-flatpak
  - plasma-discover-backend-flatpak

It does not remove gnome-software unless --include-gnome-software is passed,
because GNOME Software may have existed before the test.
EOF
}

confirm=false
include_gnome_software=false

for arg in "$@"; do
  case "$arg" in
    --yes)
      confirm=true
      ;;
    --include-gnome-software)
      include_gnome_software=true
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      usage >&2
      exit 2
      ;;
  esac
done

if [[ "$confirm" != true ]]; then
  usage >&2
  echo >&2
  echo "Refusing to make host changes without --yes." >&2
  exit 2
fi

if ! command -v apt >/dev/null 2>&1; then
  echo "apt was not found; this reset helper is intended for Ubuntu test hosts." >&2
  exit 1
fi

echo "Refreshing sudo credentials..."
sudo -v

if command -v flatpak >/dev/null 2>&1; then
  echo "Removing Flathub remotes if present..."
  flatpak remote-delete --user --force flathub >/dev/null 2>&1 || true
  sudo flatpak remote-delete --system --force flathub >/dev/null 2>&1 || true
else
  echo "flatpak command is not present; skipping remote removal."
fi

packages=(
  flatpak
  gnome-software-plugin-flatpak
  plasma-discover-backend-flatpak
)

if [[ "$include_gnome_software" == true ]]; then
  packages+=(gnome-software)
fi

echo "Purging packages: ${packages[*]}"
sudo apt purge -y "${packages[@]}"

echo "Removing packages installed only as dependencies, if any..."
sudo apt autoremove -y

echo "Reset complete."
