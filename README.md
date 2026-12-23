# gameLoop

A small 2D tile game written in Go with [Ebitengine](https://ebitengine.org/).
It is at an early stage: you walk an animated adventurer around a tile map of a
house and a path, and a button press moves on to the next map. Other sprites walk by
themselves along the dirt paths, from the map's start points to its end points.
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
| Space, left click, tap, or gamepad A/B | Start | Switch to the next map, up to the last one |
| Arrow keys (hold) | Nothing | Walk |
| Right click | Nothing | Block or open a path tile, which reroutes the walking sprites |
| E | Nothing | Quit |

The starting screen already shows the map, so the first press has no visible
effect, but the adventurer only walks after it.

## Maps

The maps are `levels/cool.json`, `levels/sweet.json` and `levels/house.json`,
played in that order. Each has a name and one or more layers of 15 by 15 tile
numbers, drawn in order. To add a map, add its file name to `levelFiles` in
`game/levels.go`.

### Tile properties

`levels/tiles.json` lists the kinds of tile, such as grass, dirt path and house.
All maps share it, and every tile number used in a map has to be in it.

| Field | Meaning |
| --- | --- |
| `name` | What the tile is |
| `sprites` | The tile numbers that show it, counted across the tile sheet from 0 at the top left |
| `spritePath` | Walking sprites keep to these tiles, like the dirt path |
| `canBecomeSpritePath` | It can be turned into a sprite path, like grass |
| `traversable` | It can be crossed, unlike a house. A sprite path has to be traversable |

Where layers overlap, the top one decides, so a house on grass counts as house.
Tile number 0 means nothing is there. In code, `Tile` on a level's board returns
the properties of one position.

Only `spritePath` affects where sprites walk so far. The adventurer ignores
`traversable`, and nothing turns grass into a path yet.

### Walking sprites

These fields in a map file set where sprites walk. All of them are optional.

| Field | Meaning |
| --- | --- |
| `starts` | Sprite path tiles where sprites set off, one sprite each, such as `{"x": 0, "y": 3}` |
| `ends` | Sprite path tiles where sprites can finish; each sprite heads for the nearest one it can reach |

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
