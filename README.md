# Create GIF

Turns selected images into a looping, compressed GIF from the right-click menu. A Finder Quick Action on Mac, and a Send to item on Windows (beta).

## Mac: install or update

Open **Terminal**, paste this and press Return:

```
curl -fsSL https://raw.githubusercontent.com/matesinc/create-gif/main/install.sh | bash
```

Finder restarts for a second. Needs macOS 13 or later. No admin password and nothing else to install.

## Mac: use

1. In Finder, Cmd-click two or more images in the order you want them.
2. Right-click, then **Quick Actions > Create GIF**.
3. Check the frame order, type the seconds per frame (decimals are fine) and press **Create GIF**.

The GIF is saved next to the first image as `name_animation.gif`. Originals are never changed. The GIF takes the size of the first image, so resize large images first.

**Not in the menu?** Choose **Customise** in the Quick Actions menu and tick Create GIF. If it isn't listed, log out and back in.

## Mac: remove

```
curl -fsSL https://raw.githubusercontent.com/matesinc/create-gif/main/uninstall.sh | bash
```

## Windows (beta)

Open **PowerShell**, paste this and press Enter:

```
irm https://raw.githubusercontent.com/matesinc/create-gif/main/windows/install.ps1 | iex
```

1. In File Explorer, select two or more images and right-click one of them.
2. On Windows 11, choose **Show more options**. Then choose **Send to > Create GIF**.
3. Set the frame order with **Move up** and **Move down**, type the seconds per frame and click **Create GIF**.

HEIC and PSD files are not supported on Windows. To remove it:

```
irm https://raw.githubusercontent.com/matesinc/create-gif/main/windows/uninstall.ps1 | iex
```

## Changing it

Edit `src/create_gif.sh` (Mac, compression is `LOSSY` near the top) or `src/mkgif` (converter, and the Windows app in `main_windows.go`), run `src/build.sh`, then push to `main`. Everyone gets the change by running the install command again.

Compression is by [gifsicle](https://www.lcdf.org/gifsicle/) 1.93, licensed under GPL v2. Its source is in `third_party`.
