# Create GIF (test): opens the Create GIF window for the selected images.
arch=amd64; [ "$(uname -m)" = arm64 ] && arch=arm64
for base in "$HOME/Library/Services" "/Library/Services"; do
  app="$base/Create GIF test.workflow/Contents/Resources/bin/create-gif-$arch"
  [ -x "$app" ] && break
done
if [ ! -x "$app" ]; then
  osascript -e 'display dialog "Create GIF is incomplete. Please install it again." with title "Create GIF" buttons {"OK"} default button 1 with icon caution'
  exit 0
fi
# run on its own, so Finder is not kept waiting while the window is open
nohup "$app" "$@" >/dev/null 2>&1 &
