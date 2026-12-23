#!/bin/bash
rm -rf "$HOME/Library/Services/Create GIF.workflow"
defaults delete com.mates.creategif >/dev/null 2>&1
/System/Library/CoreServices/pbs -flush >/dev/null 2>&1
killall Finder >/dev/null 2>&1
echo "Create GIF has been removed."
