# Create GIF: turns the selected images into a looping, optimised GIF.
export PATH="/usr/bin:/bin:/usr/sbin:/sbin"
export LANG=en_US.UTF-8
unset LC_ALL

LOSSY=30          # 0 = lossless and larger. Higher = smaller and rougher (try 80).
DEFAULT_SECS=0.5  # used until you have typed a time once

alert() {
  osascript - "$1" >/dev/null 2>&1 <<'AS'
on run argv
  tell current application to activate
  display dialog (item 1 of argv) with title "Create GIF" buttons {"OK"} default button 1 with icon caution
end run
AS
}
fail() { alert "$1"; exit 0; }

[ $# -ge 2 ] || fail "Select at least two images to make a GIF."

# Both tools live inside this Quick Action, so nothing else needs installing
arch=amd64; [ "$(uname -m)" = arm64 ] && arch=arm64
for base in "$HOME/Library/Services" "/Library/Services"; do
  bin="$base/Create GIF.workflow/Contents/Resources/bin"
  [ -x "$bin/mkgif-$arch" ] && [ -x "$bin/gifsicle-$arch" ] && break
  bin=""
done
[ -n "$bin" ] || fail "Create GIF is incomplete. Please install it again."

# ---- Ask for the frame time, showing the frame order ----
last=$(defaults read com.mates.creategif seconds 2>/dev/null)
[ -n "$last" ] || last=$DEFAULT_SECS
order=""; i=0
for f in "$@"; do
  i=$((i+1))
  if [ $i -le 15 ]; then order="$order$i.  $(basename "$f")
"; fi
done
[ $# -gt 15 ] && order="$order... and $(($# - 15)) more
"
note=""
while :; do
  secs=$(osascript - "$order" "$last" "$note" 2>/dev/null <<'AS'
on run argv
  tell current application to activate
  set msg to (item 3 of argv) & "Seconds per frame (decimals are fine, e.g. 0.75)" & return & return & "Frame order:" & return & (item 1 of argv)
  set r to display dialog msg default answer (item 2 of argv) with title "Create GIF" buttons {"Cancel", "Create GIF"} default button 2 cancel button 1
  return text returned of r
end run
AS
) || exit 0
  secs=$(printf '%s' "$secs" | tr ',' '.' | tr -d ' s')
  if printf '%s' "$secs" | grep -Eq '^([0-9]+\.?[0-9]*|\.[0-9]+)$'; then
    # GIF timing is in hundredths of a second; browsers slow down anything under 0.02s
    delay=$(LC_ALL=C awk -v s="$secs" 'BEGIN{d=int(s*100+0.5); print (d>=2 && d<=65535) ? d : 0}')
    [ "$delay" != 0 ] && break
  fi
  note="Please enter a number from 0.02 to 655.

"
done
defaults write com.mates.creategif seconds -string "$secs" 2>/dev/null

# ---- Output: next to the first image, never overwriting ----
first=$1
dir=$(dirname "$first"); name=$(basename "$first"); stem=${name%.*}
out="$dir/${stem}_animation.gif"; n=2
while [ -e "$out" ]; do out="$dir/${stem}_animation_$n.gif"; n=$((n+1)); done

tmp=$(mktemp -d "${TMPDIR:-/tmp}/creategif.XXXXXX") || fail "Could not create a temporary folder."
trap 'rm -rf "$tmp"' EXIT

# ---- Build the frames, then compress with gifsicle, the engine ImageOptim uses for GIFs ----
"$bin/mkgif-$arch" -delay "$delay" -o "$tmp/raw.gif" "$@" 2>"$tmp/err" || fail "$(cat "$tmp/err")"
lossy=(); [ "$LOSSY" -gt 0 ] && lossy=("--lossy=$LOSSY")
"$bin/gifsicle-$arch" --no-warnings -O3 "${lossy[@]}" --loopcount=forever "$tmp/raw.gif" -o "$tmp/out.gif" 2>"$tmp/err" \
  && [ -s "$tmp/out.gif" ] || fail "Could not compress the GIF: $(cat "$tmp/err")"
cp "$tmp/out.gif" "$out" 2>"$tmp/err" || fail "Could not save to that folder: $(cat "$tmp/err")"

size=$(LC_ALL=C awk -v b="$(wc -c < "$out")" 'BEGIN{ if (b>=1000000) printf "%.1f MB", b/1000000; else printf "%d KB", (b+999)/1000 }')
osascript - "$(basename "$out")" "$# frames, $size" >/dev/null 2>&1 <<'AS'
on run argv
  display notification (item 2 of argv) with title "GIF created" subtitle (item 1 of argv)
end run
AS
exit 0
