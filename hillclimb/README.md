# hillclimb

A terminal app, built on nanoui as a library, that measures nanoui against
[mygo](https://github.com/egoist/mygo) and [Clay](https://github.com/nicbarker/clay)
**without opening a window**: each scene is built, laid out and painted frame
after frame, then drawn by the GPU into an offscreen texture, as a window's
frames would be.

```sh
cd hillclimb
zig build run                                  # every scene, nanoui and mygo
zig build run -- --label "what changed"        # name the run in history.jsonl
zig build run -- --scene text,list --only nanoui --frames 600 --repeat 5
zig build run -- --only clay                   # one framework (nanoui, mygo, clay)
zig build run -- --cheap-shadow --scene boxes,dashboard --only nanoui
zig build run -- --scene letters --no-history --png /tmp/hc   # last frames as PNGs
zig build -Dportable=true && zig-out/bin/hillclimb --only nanoui --no-history

# iOS & iPadOS Simulator (Metal + CoreText, headless):
zig build $(sh ../tools/ios/zig-lib.sh) -Dtarget=aarch64-ios-simulator --prefix zig-out/ios-sim
codesign --force --sign - --timestamp=none zig-out/ios-sim/bin/hillclimb
xcrun simctl spawn booted "$PWD/zig-out/ios-sim/bin/hillclimb" --only nanoui --no-history --width 393 --height 852 --scale 3

# Android device / headless emulator (CPU raster):
zig build -Dtarget=aarch64-linux-android --prefix zig-out/android
adb push zig-out/android/bin/hillclimb /data/local/tmp/ && adb shell /data/local/tmp/hillclimb --only nanoui --no-history --width 412 --height 915 --scale 3
```

`--cheap-shadow` uses one Y-sample for CPU Gaussian shadows (faster
encode; does not match the Metal raster tests). Default is eight, as
`shader.metal`. `--width`, `--height` and `--scale` set the offscreen
surface geometry in points and scale factor; `--no-history` skips reading
and appending `history.jsonl`. `--png DIR` writes each framework's last frame
of each scene to `DIR/<framework>-<scene>.png`, so the pictures can be
compared.

Each scene runs 30 frames of warm-up, then 300 measured, three times; the
run with the lowest median frame is kept. The table shows, per scene:

| metric | what |
|---|---|
| frame CPU | building the view, layout, paint (median, p95), and nanoui's three phases |
| encode CPU | uploading and encoding the frame for the GPU |
| GPU | the command buffer's GPU time (its timestamps) |
| process CPU / frame | the process's user + system time over the run, per frame |
| draw items | nanoui's instances, mygo's scene operations with each glyph counted |

and compares nanoui with mygo (`n / m`), with nanoui's previous run (`Δ
last`) and with its best (`Δ best`). Changes within ±5% are noise.

## Scenes

- **boxes**: 600 rounded, shadowed boxes moving and changing color.
- **text**: 300 labels whose numbers change every frame.
- **scroll**: a plain column of 1000 rows, clipped, moving every frame.
- **list**: a virtualized list of 100 000 rows, scrolled every frame.
- **dashboard**: 12 cards of text, a large number and a progress bar.
- **springs**: 2 000 boxes whose targets move every frame, through `ui.motion`.
- **letters**: staggered animated text that restarts every 45 frames.

On Linux (and elsewhere without Metal) the same scenes run through
`ui.Tester` and the CPU raster, offscreen. No window opens.

## mygo's twin

`mygo/` holds two files the tool copies into a clone of mygo (`.mygo`,
cloned on first run): a test running the same scenes through mygo's own
frames, and a helper exposing mygo's offscreen Metal renderer, both built
only with the `nanoui_hillclimb` tag, so mygo's code is unchanged. Go 1.27
is fetched by `GOTOOLCHAIN=auto` if missing. The clone is pinned to mygo
`v1.0.0-beta.6`, and an unknown scene name fails the run.

The twin steps mygo's clock by 1/120 s a frame, as nanoui's Tester steps.
Its springs scene moves each box with a `Transition` spring of stiffness 240
and damping 26, nanoui's default spring. Its letters scene makes each letter
a keyed `For` row that enters from `Y(8)` and `Opacity(0)` over 250 ms,
12 ms after the letter before it; a space is a no-break space, since mygo
drops a lone space's width.

mygo's draw items count a glyph run as its glyphs and leave out clips, which
is nanoui's unit: the dashboard reads 325 on both. In the scroll scene the
pictures match, but nanoui makes about twice the instances (1221 against
575 after 300 frames, and 813 against 583 in the list scene), at scale 1 as
at scale 2. Why is not yet known.

## Clay's twin

`src/clay.zig` declares the same scenes through Clay's element API (v0.14,
fetched as a dependency; its header translated for Zig and compiled with its
implementation). Clay is a layout library and draws nothing (its renderers
are separate), so its columns are **frame CPU** (declaring the elements,
laying them out, making the render commands: what nanoui's build, layout and
paint do) and **draw items** (its render commands). No encode, GPU or process
CPU: those would need a renderer, so nanoui's include work Clay's don't. Its
text is measured by nanoui's text system, as nanoui's is. Clay has no
animation, so it skips the springs and letters scenes and their Clay columns
are blank.

Not quite like for like: nanoui's paint makes one GPU instance per glyph,
where Clay's render commands hold whole strings for a renderer to shape and
lay out later. Clay has no shadows or offsets, so its boxes are flat; its
scroll scene moves a clip's child offset. Positions match nanoui's: the
boxes, rows and cards land in the same places.

## Climbing

Change nanoui, run, keep the change if the numbers climb, label it:
`history.jsonl` records every run. Shadows count GPU time honestly: both
draw Gaussian shadows (nanoui's after GPUI's shader).
