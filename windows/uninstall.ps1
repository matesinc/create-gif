Remove-Item -Force -ErrorAction SilentlyContinue (Join-Path ([Environment]::GetFolderPath('SendTo')) 'Create GIF.lnk')
Remove-Item -Recurse -Force -ErrorAction SilentlyContinue (Join-Path $env:LOCALAPPDATA 'MATES\Create GIF')
Write-Host 'Create GIF has been removed.'
