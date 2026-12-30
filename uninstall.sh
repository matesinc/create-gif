#!/bin/bash
rm -rf "$HOME/Library/Services/Create GIF test.workflow"
/System/Library/CoreServices/pbs -flush >/dev/null 2>&1
killall Finder >/dev/null 2>&1
echo "Create GIF has been removed."
