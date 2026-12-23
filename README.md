# Create GIF

A Finder Quick Action that turns selected images into a looping, compressed GIF.

## Install or update

Open **Terminal**, paste this and press Return:

```
curl -fsSL https://raw.githubusercontent.com/matesinc/create-gif/main/install.sh | bash
```

Finder restarts for a second. Needs macOS 13 or later. No admin password and nothing else to install.

## Use

1. In Finder, Cmd-click two or more images in the order you want them.
2. Right-click, then **Quick Actions > Create GIF**.
3. Check the frame order, type the seconds per frame (decimals are fine) and press **Create GIF**.

The GIF is saved next to the first image as `name_animation.gif`. Originals are never changed. The GIF takes the size of the first image, so resize large images first.

**Not in the menu?** Choose **Customise** in the Quick Actions menu and tick Create GIF. If it isn't listed, log out and back in.

## Remove

```
curl -fsSL https://raw.githubusercontent.com/matesinc/create-gif/main/uninstall.sh | bash
```

## Changing it

Edit `src/create_gif.sh` (compression is `LOSSY` near the top) or `src/mkgif`, run `src/build.sh`, then push to `main`. Everyone gets the change by running the install command again.

Compression is by [gifsicle](https://www.lcdf.org/gifsicle/) 1.93, licensed under GPL v2. Its source is in `third_party`.
