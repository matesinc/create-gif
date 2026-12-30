#!/bin/bash
# Rebuilds the app for Mac and Windows and puts action.sh into the Quick Action. Needs Go and python3.
set -e; cd "$(dirname "$0")"; W="$PWD/../Create GIF test.workflow/Contents"
for a in arm64 amd64; do
  (cd app && CGO_ENABLED=0 GOOS=darwin GOARCH=$a go build -trimpath -ldflags="-s -w" -o "$W/Resources/bin/create-gif-$a" .)
done
(cd app && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H windowsgui" -o ../../windows/create-gif.exe .)
python3 - "$W" <<'PY'
import plistlib, sys
w = sys.argv[1]
d = plistlib.load(open(w + "/document.wflow", "rb"))
d["actions"][0]["action"]["ActionParameters"]["COMMAND_STRING"] = open("action.sh").read()
plistlib.dump(d, open(w + "/document.wflow", "wb"))
i = plistlib.load(open(w + "/Info.plist", "rb"))
i["NSServices"][0]["NSMenuItem"]["default"] = "Create GIF (test)"
plistlib.dump(i, open(w + "/Info.plist", "wb"))
PY
