foreach ($n in 'Create GIF.lnk', 'Create GIF (test).lnk') { Remove-Item -Force -ErrorAction SilentlyContinue (Join-Path ([Environment]::GetFolderPath('SendTo')) $n) }
Remove-Item -Recurse -Force -ErrorAction SilentlyContinue (Join-Path $env:LOCALAPPDATA 'MATES\Create GIF'), (Join-Path $env:LOCALAPPDATA 'MATES\Create GIF test'), (Join-Path $env:APPDATA 'MATES\Create GIF')
Write-Host 'Create GIF has been removed.'
