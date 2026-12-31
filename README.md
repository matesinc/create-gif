# Create GIF

Select images, right-click, and get a looping, compressed GIF. A Finder Quick Action on Mac, and a Send to item on Windows (beta).

## Install or update

**Mac** (macOS 13 or later). Open **Terminal**, paste this and press Return. Finder restarts for a second.

```
curl -fsSL https://raw.githubusercontent.com/matesinc/create-gif/main/install.sh | bash
```

**Windows (beta).** Open **PowerShell**, paste this and press Enter.

```
irm https://raw.githubusercontent.com/matesinc/create-gif/main/windows/install.ps1 | iex
```

No admin password is needed. Run the same line again to update.

## Use

1. Select two or more images and right-click one of them.
2. On a Mac, choose **Quick Actions > Create GIF**. On Windows, choose **Send to > Create GIF** (on Windows 11, **Show more options** first).
3. Set the seconds per frame, pick a size and quality, check the preview and click **Create GIF**.

The GIF is saved next to the first image as `name_animation.gif`. Originals are never changed or enlarged. The window is a page served only to your own computer. Your images are never uploaded. The only thing it fetches is the current version number from this repository.

## Remove

Mac: `curl -fsSL https://raw.githubusercontent.com/matesinc/create-gif/main/uninstall.sh | bash`

Windows: `irm https://raw.githubusercontent.com/matesinc/create-gif/main/windows/uninstall.ps1 | iex`

## Changing it

The app is in `src/app` (Go, with the window in `ui.html`). Set `version` in `main.go` and the `VERSION` file, run `src/build.sh`, push to `test`, and merge to `main` when the checks pass. People see an update note the next time they open the window.

Compression is by [gifsicle](https://www.lcdf.org/gifsicle/) 1.93, licensed under GPL v2. Its source is in `third_party`.
