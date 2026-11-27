# Rafkill (Go edition)

From the repository root, with Go 1.27.4 or later:

```sh
go run ./game/rafkill
# Or build a standalone executable:
go build -o /tmp/rafkill-go ./game/rafkill
```

The executable embeds the entire `data/` directory and the bundled soundtrack. Sprites and sound effects load directly from `data/graphics/` PNGs and `data/sound/` Ogg/Vorbis files via the embedded filesystem. It can run from any directory and does not need Allegro or the C++ build. On Debian/Ubuntu, install the Ebitengine build prerequisites with:

```sh
sudo apt install gcc libc6-dev libasound2-dev libgl1-mesa-dev \
  libx11-dev libxcursor-dev libxi-dev libxinerama-dev libxrandr-dev \
  libxxf86vm-dev libglfw3-dev
```

Mission music uses [`kazzmir/tracker`](https://github.com/kazzmir/tracker). Each sortie randomly picks a `.mod`, `.s3m`, `.xm`, or `.it` track from `music/`, falling back to the embedded soundtrack if needed. To force a particular track, run `go run ./game/rafkill -music path/to/track.s3m`.

## Controls

- **Arrow keys**, **WASD**, or **numpad 2/4/6/8** — steer. **X** also moves down.
- **Space**, **Enter**, or **numpad Enter** — fire.
- **Alt** — cycle equipped accessories without disabling your primary guns.
- **P** or **Esc** — pause or resume. Press **Q** while paused to abort the sortie and return to the hangar.
- **Caps Lock** — same as **Esc** everywhere, including quitting from the title screen.
- **F11** — toggle fullscreen.

Use **↑/↓** and **Enter** in menus. Between missions, the Buy Menu opens **Weapon Menu** (weapon bays and accessories), **Hull Menu** (repairs and hull upgrades), and **Save Game**. Select **Next Level** or press **L** to launch. In a weapon bay, **Enter** buys or upgrades the selected weapon, and **Delete** sells it if eligible. **Esc** or **Caps Lock** goes back. Clear whole formations for extra pickups and spend the credits you earn on repairs, weapons, and hulls.

The game saves at the start of a campaign, after purchases or sales, and after clearing a sector. **Continue** starts in the hangar before the saved sector. The default path is `rafkill/checkpoint.json` under your user config directory. Pass `-save PATH` to use a separate file, `-save ''` to keep only an in-memory checkpoint, `-mute` to skip audio initialization, or `-l` to disable terrain.

Each sortie generates a new scrolling terrain texture with the original color palette. Use `-l` or the Background option to turn it off.

On **Normal**, **Hard**, and **Ace**, the battlefield is 50% wider than the window and scrolls as you steer. The upper-left radar shows the whole field: enemies in orange and your ship in green.

## Gun range

Run `go run ./game/rafkill/test/guns` to try all 20 weapons on the starter ship without starting a campaign. **Q/E** select the previous/next gun, **A/S** raise/lower power, **arrow keys** steer, and **Space/Enter** fire. Press **T** to toggle practice targets, or **Esc/Caps Lock** to quit.

## Extracted assets

The PNG filenames retain the original sprite indices and names. The legacy `data/raptor.dat` and `data/raptor.h` have been removed, so the C++ edition no longer builds and runs from this checkout. If you need to regenerate the PNGs, pass a copy of the old archive to `go run ./game/rafkill/tools/extract-graphics -input /path/to/raptor.dat`.

The original sound archive and its index header have also been removed. To regenerate the sound effects from an archived copy, install FFmpeg with `libvorbis` support and run `go run ./game/rafkill/tools/extract-sound -input /path/to/sound.dat`. FFmpeg is not needed to build or run the game.

## Implementation

This is a gameplay port, not a binary-compatible recreation. It uses the original eight `.lev` rule sets and ship sprites, but rebalances the weapons, enemy patterns, and collision shapes, and adds a guardian at the end of each sector. The Go edition has its own checkpoint format and does not import legacy `.rap` saves.

`lib/coroutine`, based on the Master of Magic helper, lets the title, flight, and hangar own their local update loops. Each loop yields to Ebitengine between ticks. The simulation, asset decoders, save format, and tracker streaming have headless tests:

```sh
go test ./...
```
