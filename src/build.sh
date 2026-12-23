#!/bin/bash
# Rebuilds mkgif and puts create_gif.sh back into the Quick Action. Needs Go and python3.
set -e; cd "$(dirname "$0")"; W="$PWD/../Create GIF.workflow/Contents"
for a in arm64 amd64; do
  (cd mkgif && CGO_ENABLED=0 GOOS=darwin GOARCH=$a go build -trimpath -ldflags="-s -w" -o "$W/Resources/bin/mkgif-$a" .)
done
python3 - "$W/document.wflow" <<'PY'
import plistlib, sys
p = sys.argv[1]; d = plistlib.load(open(p, "rb"))
d["actions"][0]["action"]["ActionParameters"]["COMMAND_STRING"] = open("create_gif.sh").read()
plistlib.dump(d, open(p, "wb"))
PY
