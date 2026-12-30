Remove-Item -Force -ErrorAction SilentlyContinue (Join-Path ([Environment]::GetFolderPath('SendTo')) 'Create GIF (test).lnk')
Remove-Item -Recurse -Force -ErrorAction SilentlyContinue (Join-Path $env:LOCALAPPDATA 'MATES\Create GIF test')
Write-Host 'Create GIF has been removed.'
