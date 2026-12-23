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

Run it from the repository root, because the game opens `config.json`,
`adventurers.json`, the sprite sheets and the maps in `levels/` by relative path:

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

## Adventurers

`adventurers.json` lists the adventurers. Each has its own sprite sheet and stats.
You play the one named `Hero`, and the walking sprites are all the one named
`Walker`; the two names are set in `game/adventurer.go`.

| Field | Meaning |
| --- | --- |
| `name` | What the adventurer is called; no two can share a name |
| `spriteSheet` | Its sprite sheet, relative to `adventurers.json` |
| `health` | More than 0 |
| `armor`, `defense`, `strength`, `attack` | 0 or more |
| `speed` | Screen pixels moved per tick, more than 0. There are 60 ticks a second |
| `size` | `very small`, `small`, `medium`, `large` or `very large`, drawn at 0.5, 0.75, 1, 1.5 or 2 times the art's size |

Only `speed` and `size` change the game so far. The others are loaded, but there
is no combat to use them yet.

Every sheet needs the same layout as `adventurer_sprite_sheet_v1.1.png`: 32 by 32
frames facing right, with 13 standing frames in the first row and 8 running frames
in the second.

## Tests

```sh
go test ./...
```

The tests need a display. On a machine without one, use
`xvfb-run -a go test ./...`.
