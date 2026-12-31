# Installs or updates Create GIF (beta) for the current Windows user. No admin rights needed.
function Install-CreateGif {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    $base = "https://raw.githubusercontent.com/matesinc/create-gif/$(if ($env:CREATE_GIF_BRANCH) { $env:CREATE_GIF_BRANCH } else { 'main' })/windows"
    $dir = Join-Path $env:LOCALAPPDATA 'MATES\Create GIF'
    $files = 'create-gif.exe', 'gifsicle.exe'

    Write-Host 'Downloading Create GIF...'
    New-Item -ItemType Directory -Force -Path $dir | Out-Null
    try {
        # download everything first, so a failed update leaves the old version working
        foreach ($f in $files) { Invoke-WebRequest -UseBasicParsing "$base/$f" -OutFile (Join-Path $dir "$f.new") }
        foreach ($f in $files) { Move-Item -Force (Join-Path $dir "$f.new") (Join-Path $dir $f) }
    } catch {
        Write-Host "Install failed: $($_.Exception.Message)"
        Write-Host 'Close Create GIF if it is open, check your connection and try again.'
        return
    }

    $exe = Join-Path $dir 'create-gif.exe'
    $shell = New-Object -ComObject WScript.Shell
    $link = $shell.CreateShortcut((Join-Path ([Environment]::GetFolderPath('SendTo')) 'Create GIF.lnk'))
    $link.TargetPath = $exe
    $link.WorkingDirectory = $dir
    $link.Description = 'Turn the selected images into a looping GIF'
    $link.Save()
    Remove-Item -Force -ErrorAction SilentlyContinue (Join-Path ([Environment]::GetFolderPath('SendTo')) 'Create GIF (test).lnk')
    Remove-Item -Recurse -Force -ErrorAction SilentlyContinue (Join-Path $env:LOCALAPPDATA 'MATES\Create GIF test')

    Write-Host 'Done. In File Explorer, select two or more images, right-click, then Send to > Create GIF.'
    Write-Host 'On Windows 11, choose Show more options first.'
}
Install-CreateGif
