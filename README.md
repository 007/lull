# lull

A terminal screensaver. It draws an animated effect until you press a key.

## Usage

```
lull [--list] [--fps n] [--filter color] [--break] [--gfx] [effect]
```

With no effect name, lull picks one at random. Flags may come before or after the effect name, as in `lull starfield --filter fad`.

| Flag             | Meaning                                                                              |
|------------------|--------------------------------------------------------------------------------------|
| `--break`        | Ignore key presses. Exit only on ctrl+c or SIGINT/SIGTERM.                           |
| `--filter color` | Recolor the output. Takes a hex color such as `fad` or `#ffaadd`, or a named filter. |
| `--fps n`        | Frames per second, 10 to 30. Default 30.                                             |
| `--gfx`          | Draw with the kitty graphics protocol if the terminal supports it.                   |
| `--list`         | Print the available effects and exit.                                                |

Effects: `boids`, `bwplasma`, `fire`, `mystify`, `plasma`, `starfield`.

`fire` uses the `fire` filter and `plasma` uses the `sunset` filter unless `--filter` is given.

With `--gfx`, each frame is drawn with the kitty graphics protocol, which kitty, Ghostty, and iTerm2 support. Each frame is sent as an image at the same resolution as braille mode (2x4 pixels per cell), scaled by the terminal to fill the window. Every pixel is drawn solid in its own color instead of as a braille dot. At startup lull asks the terminal whether it supports the protocol and draws braille until it answers yes, so terminals without support, and tmux, keep braille.

Named filters: `fire`, `noise`, `rainbow`, `sunset`.

## Install

Download a binary for your platform from the Releases page:

| Platform             | File                |
|----------------------|---------------------|
| macOS, Apple silicon | `lull-darwin-arm64` |
| Linux, arm64         | `lull-linux-arm64`  |
| Linux, x86_64        | `lull-linux-amd64`  |

`SHA256SUMS` lists a checksum for each file. Check a download with `shasum -a 256 -c SHA256SUMS --ignore-missing`.

Rename the file to `lull`, make it executable with `chmod +x lull`, and put it on your `PATH`.

The macOS binary is ad-hoc signed but not notarized. If you download it with a browser, macOS blocks it on first run. Clear the quarantine flag with `xattr -d com.apple.quarantine lull`. Downloads made with `curl` are not quarantined.

## Build from source

Requires the Go version named in `go.mod`.

```
go build -o lull .
```

Run the tests with `go test ./...`.

## Releases

Pushing a tag that starts with `v` runs `.github/workflows/release.yml`.  The workflow runs the tests, builds the three binaries listed above, and publishes them with `SHA256SUMS` as a GitHub release for that tag.

```
RELEASE_DATE=$(date +%Y%m.%-d)
git tag v${RELEASE_DATE}.0
git push origin v${RELEASE_DATE}.0
```
