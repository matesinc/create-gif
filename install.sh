#!/bin/bash
# Installs or updates the Create GIF Quick Action for the current user. No admin password needed.
REPO="${CREATE_GIF_REPO:-matesinc/create-gif}"
BRANCH="${CREATE_GIF_BRANCH:-main}"

main() {
  set -eu
  [ "$(uname -s)" = Darwin ] || { echo "Create GIF only works on a Mac."; exit 1; }
  if [ "$(sw_vers -productVersion | cut -d. -f1)" -lt 13 ]; then
    echo "Create GIF needs macOS 13 or later."; exit 1
  fi
  dest="$HOME/Library/Services"; name="Create GIF.workflow"
  tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT

  echo "Downloading Create GIF..."
  curl -fsSL "https://github.com/$REPO/archive/refs/heads/$BRANCH.tar.gz" -o "$tmp/c.tgz" \
    || { echo "Download failed. Check your connection and try again."; exit 1; }
  mkdir "$tmp/x"; tar -xzf "$tmp/c.tgz" -C "$tmp/x" --strip-components=1
  [ -f "$tmp/x/$name/Contents/document.wflow" ] || { echo "The download was incomplete. Try again."; exit 1; }
  chmod 755 "$tmp/x/$name/Contents/Resources/bin/"*

  mkdir -p "$dest"; rm -rf "${dest:?}/$name" "${dest:?}/Create GIF test.workflow"; cp -R "$tmp/x/$name" "$dest/"

  # Make macOS notice the new Quick Action
  /System/Library/CoreServices/pbs -flush >/dev/null 2>&1 || true
  /System/Library/CoreServices/pbs -update >/dev/null 2>&1 || true
  killall Finder >/dev/null 2>&1 || true

  echo "Done: version $(cat "$tmp/x/VERSION"). In Finder, select two or more images, right-click, then Quick Actions > Create GIF."
  echo "Not there? Choose Customise in that menu and tick Create GIF, or log out and back in."
}
main
