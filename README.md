# gameLoop

A small 2D tile game written in Go with [Ebitengine](https://ebitengine.org/).
It is at an early stage: you walk an animated adventurer around a tile map of a
house and a path, and a button press swaps to a second map. Other sprites walk by
themselves from the map's start points to its end points, going around the house.
The adventurer has no collision yet, so it can still walk over the house.

## Running it

You need Go 1.24 or newer. On Linux, Ebitengine also needs a C compiler and a
few system libraries; see its
[install guide](https://ebitengine.org/en/documents/install.html).

Run it from the repository root, because the game opens `config.json`, the
sprite sheet and the maps in `levels/` by relative path:

```sh
go run ./cmd
```

## Controls

| Input | On start | While playing |
| --- | --- | --- |
| Space, left click, tap, or gamepad A/B | Start | Switch to the second map |
| Arrow keys (hold) | Nothing | Walk |
| Right click | Nothing | Block or open a tile, which reroutes the walking sprites |
| E | Nothing | Quit |

The starting screen already shows the map, so the first press has no visible
effect, but the adventurer only walks after it.

## Maps

The maps are `levels/cool.json` and `levels/sweet.json`. Each has a name and one
or more layers of 15 by 15 tile numbers, drawn in order. The two file names are
set in `game/levels.go`, so adding a third map needs a code change.

### Walking sprites

These fields in a map file set where sprites walk. All of them are optional.

| Field | Meaning |
| --- | --- |
| `starts` | Tiles where sprites set off, one sprite each, such as `{"x": 0, "y": 3}` |
| `ends` | Tiles where sprites can finish; each sprite heads for the nearest one it can reach |
| `solidTiles` | Tile numbers that sprites have to walk around |

Positions count from 0 at the top left. To change the route from code while a
level is running, call `SetBlocked` or `SetEnds` on the game's `Route`; sprites
already walking follow the new route from the next tile. A sprite with no way
through waits until one opens.

## Tests

```sh
go test ./...
```

The tests need a display. On a machine without one, use
`xvfb-run -a go test ./...`.
