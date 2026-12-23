# gameLoop

A small 2D tile game written in Go with [Ebitengine](https://ebitengine.org/).
It is at an early stage: it draws a tile map of a house and a path, and a button
press swaps to a second layout. An adventurer sprite sheet is loaded, but the
character is not drawn or movable yet.

## Running it

You need Go 1.24 or newer. On Linux, Ebitengine also needs a C compiler and a
few system libraries; see its
[install guide](https://ebitengine.org/en/documents/install.html).

Run it from the repository root, because the game opens `config.json` and the
sprite sheet by relative path:

```sh
go run ./cmd
```

## Controls

| Input | On start | While playing |
| --- | --- | --- |
| Space, left click, tap, or gamepad A/B | Start | Switch to the second layout |
| E | Nothing | Quit |

The starting screen already shows the map, so the first press has no visible effect.

## Tests

```sh
go test ./...
```

The tests need a display. On a machine without one, use
`xvfb-run -a go test ./...`.
