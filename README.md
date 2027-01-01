# gameLoop

A small 2D tile game written in Go with [Ebitengine](https://ebitengine.org/).
It is at an early stage: you walk an animated adventurer around a tile map of a
house and a path, and N moves on to the next map. Army units walk by
themselves along the dirt paths, from the map's start points to its end points,
until the adventurer recruits and commands them.
The adventurer can also cross the grass, but not the house or the flowers.

## Running it

You need Go 1.24 or newer. On Linux, Ebitengine also needs a C compiler and a
few system libraries; see its
[install guide](https://ebitengine.org/en/documents/install.html).

Run it from the repository root, because the game opens `config.json`,
`entities.json`, the sprite sheets and the maps in `levels/` by relative path:

```sh
go run ./cmd
```

## Controls

| Input | On start | While playing |
| --- | --- | --- |
| Space, or gamepad A/B | Start | Attack; see [Attacking](#attacking) |
| Left click or tap | Start | On the map: show that tile in the [panel](#the-panel), select the [army](#adventurers-and-armies) there, and turn a [starting position](#recruiting) on or off. In the panel: press a button |
| WASD or arrow keys (hold) | Nothing | Walk, in any phase |
| Shift | Nothing | [Queue](#recruiting) one more of the unit that was last queued, in any phase |
| R | Nothing | Units on the map within 4 tiles join the army, in the standby phase |
| Right click | Nothing | Send the active [army](#adventurers-and-armies) to that tile, in any phase |
| T | Nothing | Attach the active army to the adventurer, or detach it, in any phase |
| Q | Nothing | [Rotate](#positions) the active army to the left, in any phase |
| E | Nothing | Rotate the active army to the right |
| F | Nothing | [Reinforce](#reinforcing-and-swapping) the active army from armies next to it, or call that off, in any phase |
| G | Nothing | [Swap](#reinforcing-and-swapping) the front unit of the active army with an army next to it, or call that off, in any phase |
| 1 | Nothing | Active army follows behind the adventurer; the commands on 1 to 4 work in any phase |
| 2 | Nothing | Active army follows in front of the adventurer |
| 3 | Nothing | Active army stops |
| 4 | Nothing | Active army marches to the end point |
| P | Nothing | [Pause](#pausing-and-skipping) the current phase, or resume it |
| K | Nothing | [Skip](#pausing-and-skipping) to the next phase |
| B | Nothing | Block or open the path tile under the mouse cursor, which reroutes the units |
| N | Nothing | Switch to the next map, up to the last one |
| Enter | Nothing | Try again after the adventurer has fallen |
| Escape | Nothing | Quit |

The starting screen already shows the map, so the first press has no visible
effect, but the adventurer only walks after it.

### The panel

The panel on the right of the map shows, from top to bottom:

- The turn, the phase, and the time until the next phase, with the buttons to [pause and
  skip](#pausing-and-skipping). When more fights wait for their round in combat, it shows the longest
  that it can take, with a `<` in front.
- The active army's size and weight, and whether it is attached: following, [catching up or unable to
  get there](#catching-up), or detached with what it does instead. The button next to it attaches or detaches it.
- The active army's units by [position](#positions), with the health each has left, and the buttons to rotate them.
- The tile that was last clicked, and every army with someone on it: how many of them are
  there, and the health and weight of the whole army. For an enemy army that is the only one there, also its positions.
  With too many armies to fit, the first ones go without their health and weight.
- The battle stats in the combat phase, and in the second main phase after skipping combat. The controls show at other times.
- What the [queue](#recruiting) of new units is waiting for, and a button for each kind of unit with how many of them
  are in it. Undo takes the last one out again.
- Buttons, which do the same as their keys. They are gray when they do nothing at the moment,
  and the active army's command has a yellow line.

The line below the map lists the units in the queue, in order.

It is in `game/panel.go`.

### Recruiting

The map's start points are also the starting positions for new units, and have a yellow line. A left click
turns one on, which makes it green, and another click turns it off. Only one can be on at a time, so
turning one on turns off the other. On a new map all are off.

Each kind of unit in `armyUnits` in `entities.json` has a button in the panel, which puts one in the queue.
This works in any phase. Shift queues another of the last kind, which has a yellow line around its button. Up to 9 units
can wait in the queue, and a new map empties it.

New units march to the end point by default. The `New` button sets what the units queued after that do instead: march, follow the adventurer, or
stop where they come in. The line with the queue shows it behind each unit that won't march. A new map goes back to marching.

The units come in during the main and second main phases, in the order of the queue, at the starting position that is on. Those who march or stop
form an army with the other new units there that do the same, up to a [full](#adventurers-and-armies) one. Those who follow go
straight into the attached army, or into a new one if none is attached. If the attached army is full, they stop there in another army.
While no starting position is on, or there is no room on the
[tile](#full-tiles) or under the [friendly cap](#friendly-cap), the queue waits. A new unit can't move until the next
standby phase is over, and has a pale line under it until then. So one that comes in during second main moves in the next main phase, and one that
comes in during main has to wait for the main phase of the next turn. It does fight if an enemy is next to it. The rules are in `game/recruit.go`.

## Phases

While you play, the game loops through six phases: start, standby, main, combat,
second main and end, then start again. Once through all six is a turn. The [panel](#the-panel) shows
the current turn, counted from 1, and phase. The loop begins with the first press, and
starts over at turn 1 when the map changes.

| Phase | Ticks | What can happen |
| --- | --- | --- |
| Start | 5 | Nothing yet |
| Standby | 180 | Have units on the map join. New units can move from the next phase on |
| Main | 120 | All units move, armies carry out their commands, and [queued](#recruiting) ones come in. At the very end, the game finds the fights for combat |
| Combat | 432 | The fights happen, and the battle stats show |
| Second main | 120 | Queued units come in, and armies next to each other can [swap](#reinforcing-and-swapping) units. Units don't move otherwise |
| End | 5 | Nothing yet |

There are 60 ticks a second. The lengths are set one by one in `game/phase.go`. Keys
pressed in a phase that doesn't allow them do nothing.

The adventurer can walk and attack in every phase, as far as the player likes. Units keep to their
phases: they catch up with it in the next main phase, unless they have another command.

In one main phase, every unit can move 2 tiles for each point of speed, rounded down to
whole tiles, but at least 1. An army counts with the speed of its slowest unit. The 2
is `tilesPerSpeed` in `game/phase.go`. Units always end the phase on a whole tile, so
they don't set off when there is too little time left to get to the next one.

An army that can't get where it is going with the tiles and time it has left goes as far as it
can, in [formation](#formation), and goes on in the next main phase.

Once the adventurer stops next to an enemy, the units that follow spread out onto free
path tiles next to that enemy army, so that they take part in the fight. The
same happens when the first marching units get to an end point next to an enemy. A unit
picks from the tiles that it has the speed and time left to get to: first those with the
fewest others of its army, then the closest. One that can't get to any stays in formation,
and tries again in the next main phase. As units don't leave the path, only a few fit next to an
enemy at the end of a narrow one.

### Pausing and skipping

A paused phase goes on until everything in it is done, such as the moves in the main phase and all the
fights in combat. Then it waits instead of ending, until the player resumes or skips it. What the phase allows
still works in the meantime, such as recruiting, and the adventurer can walk and attack. In a paused main phase, units
can use up all their tiles, however late they get their orders. A pause is for one phase only, so the next one
runs as usual.

Skipping plays the rest of the phase at once, by the same rules, and goes on to the next one: units finish their moves,
and all the fights are fought to the end. The adventurer stands still meanwhile. It doesn't attack in the fights, as that
takes [Space](#attacking), but enemies in them still attack it. A skirmish waits until the skipping is over.
The rules are in `game/pause.go`.

### Attacking

The adventurer attacks only when the player presses Space, and only enemies that it stands next to, on
one of the 8 tiles around them. If there are none, Space does nothing, and starts no fight.

Of those next to it, the attack goes to the enemy closest to the mouse cursor, wherever the cursor is. If two are equally close, it is the one with the
lower position. Attack speed sets how long the adventurer has to wait before the next attack: 96 ticks for
`slow`, 48 for `normal` and 32 for `fast`. Space pressed before that is kept until then.
In one combat phase, it can attack no more often than the table in [Combat](#combat) says. The rules
are in `game/aim.go`.

An attack outside the combat phase starts a skirmish, between the adventurer and the army of that
enemy. Everyone in that army who stands next to the adventurer fights back, at their own attack speed and with
the same rolls as in [combat](#combat). Nobody else takes part, not even the adventurer's own army.
The skirmish goes on until the adventurer walks away from that army or one side has fallen. If it is still going
when the combat phase begins, it becomes one of the fights there. The rules are in
`game/skirmish.go`.

### Combat

A fight is one army against one enemy army, however many are in them, when someone from
one stands on one of the 8 tiles around someone from the other. Three against three is
one fight. All the fights in one combat phase are the battle. These are the armies:

- The adventurer and the army attached to it.
- Each detached army.
- Units that nobody has recruited, with those they stand together with, on the same tile
  or on tiles that touch.
- Enemies, with those they stand together with in the same way.
- A boss, always alone.

The game finds the fights at the end of the main phase. In the combat phase, up to 3 of
them run at the same time, each in its own goroutine. When all of those are finished, it
picks the next 3 from the fights that are still valid, and so on until none are left. A
fight is off if nobody left in one army stands next to someone left in the other. The 3
is `maxFights` in `game/fight.go`.

Everyone in an army has a [position](#positions) in it, counted from 1. In a fight that the adventurer is next to,
it has position 1 itself, and the units of the attached army count one position further back than usual. When
someone falls, the ones behind move up after the battle.

Only those take part who have made it to a tile next to the other army by the end of the
main phase. Everyone further back sits the fight out: they don't hit, and nobody hits them.

When a fight starts, everyone who takes part locks onto the opponent with the same position. If
that one isn't in the fight or has fallen, or their army is bigger, they take the closest
position, and the lower one of two that are equally close. So with all of 5 against 3, positions
3, 4 and 5 all attack position 3, and nobody attacks 4 and 5. The rules are in `game/ranks.go`.
They keep that opponent until it falls, or is the adventurer and walks away. Then their attacks that are left go to the closest
position still standing in the fight, by the same rule.

The adventurer attacks only with [Space](#attacking), but enemies next to it attack it by themselves. It
can walk up to a fight that is going on and join it with an attack. Attacking an enemy that is in no fight
starts a skirmish, in the combat phase too.

Combat has 48 steps, and attack speed sets in which of them everyone else attacks:

| `attackSpeed` | Attacks | Every |
| --- | --- | --- |
| `slow` | 4 | 12 steps |
| `normal` | 8 | 6 steps |
| `fast` | 12 | 4 steps |

Everyone attacks in the first step. Attacks in the same step land at the same time, so whoever
falls still gets in the attack of that step, but none after it. A step takes 8 ticks, and after the
last one there are 48 more for those who fall at the end. These are `combatSteps` and
`stepTicks` in `game/phase.go`. With more than 3 fights, each group of 3 gets
its own 48 steps, so the phase takes longer. Someone next to two enemy
armies is in two fights, and their attacks take turns between those.

Each attack rolls anew for both sides:

- Attack is 3 plus a roll from 0 to the attacker's `attack`.
- Defense is 2 plus a roll from 0 to the target's `defense`.

Rolls are whole numbers, and all equally likely. The attack hits if it is higher than the
defense. Otherwise it is blocked and does nothing. `attack` and `defense` only
decide this, not the damage. The 3 and the 2 are `baseAttack` and
`baseDefense` in `game/combat.go`.

A hit then rolls for damage, which is a roll from 1 to the attacker's `strength` minus a roll
from 0 to the target's `armor`. If nothing is left, the hit does no damage, and
`*clink*` shows above the target for half a second. A hit whose strength roll is the highest
possible, or above it, is a crit, and `*crit*` shows above the target for just as long. It is only a graphic: the
damage stays the same. If the armor stops a crit, both show. The rules are `hits` and `damage` in
`game/combat.go`. Enemies and
units without health are gone at the end of the phase, or in a skirmish as soon as they are down. If the adventurer falls, the level stops, and Enter
starts it over with full health. Nothing else heals anyone.

Everyone who attacks turns to their opponent. Once the attack is over, those who
were hurt flinch and their health bars drop, while those who blocked, or whose armor stopped the
hit, stand still. Those who fall stay down until they are gone. This is in
`game/scene.go`, and doesn't change who hits whom.

The battle stats show during the combat phase, if there is an enemy on the map, in the
[panel](#the-panel). The first line has the turn and how many fights there
were:

| Line | Who it adds up |
| --- | --- |
| `Hero's army` | The adventurer and all its armies, near the enemy or not |
| `Unrecruited` | The units that nobody has recruited |
| `Red Knight` | The boss, or all of them together on a map with several |
| `Enemies` | All other enemies |

`Hits` is how many of the group's attacks got through the defense, out of all of them, such as
`4/6`. It includes hits that the armor stopped.
`Damage` is the health that the group took from its targets in this battle, and
`HP left` is what the group has left after it, out of its full health. A line is left out
when nobody is in it. The stats are in `game/battle.go`.

Enemies have a red line and a health bar. They stand still on the path, three
to a tile, and nobody can walk onto their tile. The adventurer and units get a blue health bar once they are hurt.

### The boss

The Red Knight, who is very large, guards the door on the split, simple and house maps. He is an enemy like the
others, and stands alone on one tile. Units heading for an end point that an enemy
holds go to the path tiles next to that enemy instead, and fight from there.

An army of three medium enemies waits on the tile in front of him. On the split and simple maps they block the
only way to him. On the house map, units can get to the tiles beside him and beside them, and hit him from both.

The split map has two more Red Knights, each with three guards of his own: one at the top left corner of the path and
one at the bottom right corner. They are listed under `moreBosses` in the map file, and don't matter for the waves.

On the house map, while he stands, a new wave of units sets off every few turns: one from each start
point that has room, up to the [friendly cap](#friendly-cap). Once he is defeated the waves stop, and the units go on to the
door. His stats are in `entities.json`, and the map file sets his place and the waves.

## Maps

The maps are `levels/split.json`, `levels/simple.json`, `levels/cool.json`, `levels/sweet.json` and
`levels/house.json`, played in that order.

The split map is for testing on a bigger map, of 30 by 45 tiles. From one start point at the bottom, a
single path splits to the left and right. Both sides go up, are equally long, and come together again 8 tiles below the house, where
the Red Knight and his three guards are at the door. The left side
is blocked at its top corner and the right side at its bottom corner, by a Red Knight and three guards each, so there is a
group to defeat on either way. An army that marches takes the left side, where it can get closer to the house, and
units that nobody has recruited take the right side.

The simple map is for quick testing: one start
point at the bottom, a path one tile wide, and the Red Knight and his three guards at the
door, with no waves. Each map has a name and one or more layers of tile
numbers, drawn in order. A layer has 15 by 15 of them, unless the file sets another `width` and `height`. The largest
possible map is `mapWidth` by `mapHeight` in `game/route.go`, which is 30 by 45. To add a map, add its file name to `levelFiles` in
`game/levels.go`.

The window is as big as the map needs, so it changes size when a map of another size comes up. Everything is drawn at
twice its size, or smaller if the window wouldn't fit on the monitor. This is in `game/window.go`.

### Tile properties

`levels/tiles.json` lists the kinds of tile, such as grass, dirt path and house.
All maps share it, and every tile number used in a map has to be in it.

| Field | Meaning |
| --- | --- |
| `name` | What the tile is |
| `sprites` | The tile numbers that show it, counted across the tile sheet from 0 at the top left |
| `spritePath` | Units never leave these tiles, like the dirt path |
| `canBecomeSpritePath` | It can be turned into a sprite path, like grass |
| `traversable` | It can be crossed, unlike a house. A sprite path has to be traversable |
| `capacity` | How much space it has for entities, more than 0. Optional, 3 if left out |

Where layers overlap, the top one decides, so a house on grass counts as house.
Tile number 0 means nothing is there. In code, `Tile` on a level's board returns
the properties of one position.

Units and enemies keep to sprite paths. The adventurer can go anywhere that is `traversable`.
Nothing turns grass into a path yet.

### Start and end points

These fields in a map file set where units walk. All of them are optional.

| Field | Meaning |
| --- | --- |
| `starts` | Sprite path tiles where units set off, one each, such as `{"x": 0, "y": 3}` |
| `ends` | Sprite path tiles where units can finish; each unit heads for the nearest one it can reach |

`hero` is the tile that the adventurer starts on, such as `{"x": 14, "y": 42}`. Without it, the adventurer keeps its place from
the last map, or starts below the house if that place isn't on this map.

`enemies` works the same way: it lists the sprite path tiles that enemies stand on, but not
start points. List a tile once for each enemy on it. The game doesn't start if a map has
enemies off the path, or more on a tile than [fit there](#full-tiles). The maps here have
three medium ones on each tile.

These two put the [boss](#the-boss) on a map:

| Field | Meaning |
| --- | --- |
| `boss` | The sprite path tile that he stands on |
| `waveTurns` | A new wave comes every this many turns, a turn being all six phases. With 0 or without it, only the first units come |

Positions count from 0 at the top left. To change the route from code while a
level is running, call `SetBlocked` or `SetEnds` on the game's `Route`; units
already walking follow the new route from the next tile. A unit with no way
through waits until one opens.

### Full tiles

The units on a tile can't take up more space together than its `capacity`. How
much each one takes up depends on its size:

| Size | Space |
| --- | --- |
| `very small` | 0.5 |
| `small` | 0.75 |
| `medium` | 1 |
| `large` | 1.5 |
| `very large` | 2.75 |

So a tile with the default capacity of 3 holds three medium entities, two large ones,
or a single very large one. The sizes are set in `game/entity.go`.

- A unit walking between two tiles takes up space on both until it arrives.
- Units don't walk onto a tile that [another army](#one-army-on-a-tile) is on, even if there is room.
- A unit goes around tiles that it can't walk onto if those there stay, and to
  another end point if the nearest one is taken. If there is no other way, it goes as
  close as it can and waits for room.
- The adventurer takes up no space and can walk onto a full tile, but not onto an enemy's.
- Entities that are already too many for a tile when a map starts stay there, but
  nobody else can join them.

An entity alone on its tile is drawn in the middle of it, and so is the adventurer once it stops walking.
Entities on the same tile are drawn in a formation: two one ahead of the other, three in a
triangle, and more in two rows, with [position 1](#positions) at the front. This changes only how
they look, and there is no collision detection. The formations are in
`game/formation.go`.

Every tile that someone stands on or is walking to has a glowing outline: blue for the adventurer and units, recruited or
not, and red for enemies. It slowly gets brighter and dimmer, and is behind everything else on the map. It is in `game/glow.go`.

### Friendly cap

The adventurer and all units on the map, recruited or not, can count to at most 20
together. How much each one counts depends on its size:

| Size | Count |
| --- | --- |
| `very small`, `small` | 1 |
| `medium`, `large` | 2 |
| `very large` | 5 |

A new unit that would go over the cap doesn't set off; its start point tries again with
the next wave. Enemies and the boss don't count. The cap is `friendlyCap` in
`game/crowd.go`, and the counts are set in `game/entity.go`, separately from the space
and weight of each size.

## Adventurers and armies

Adventurers and army units are both entities, so they have the same properties. A
player controls an adventurer, while units walk by themselves.

An adventurer can have several armies, but only one can be attached to it. It can recruit only
units that nobody has recruited yet. They join the attached army, or start a new one if there is none.

An army has to fit on a single tile, so its units can take up at most 3 [space](#full-tiles) together, such as three medium
ones. The panel says when it is full. Units on the map that don't fit when they join with R go into another army, which marches on:
they join a marching army on their own tile if that has room, or start one. The limit is `armySpace` in `game/army.go`.

A blue line marks recruited units. Every map starts with new units and no army. An army that has
lost all its units is gone.

Orders go to the active army, whose blue lines have a green edge. A left click on a tile makes the army there the
active one; if there are several, clicking again goes on to the next. The adventurer's own tile counts for
the attached army.

- An attached army follows the adventurer, behind or in front, or is still catching up. Attaching
  an army detaches the one that was attached before, which then stops.
- A detached army does what it was last told: stop, march to the end point, or go to a tile. Each of
  those orders also detaches an attached army.

An army that was sent to a tile stays there. If that is off the path, such as on grass, it goes to the closest
path tile instead. Units that don't fit on one tile go to the closest ones. On an enemy's tile or next to one, they
spread out on the path around that enemy army to fight it. All of this takes place in the main phase, within the
army's speed, whenever the order was given. The rules are in `game/adventurer.go`, `game/army.go` and `game/move.go`.

### One army on a tile

An army never walks onto a tile that another army or its units are on, whatever its command and however much room there is.
It waits behind them, and moves up when they go on or are defeated. Two armies that meet on a narrow path both
stop. The same goes for units that nobody has recruited, who count as one army for this, so they still share tiles with each other.
Only the player can have units of two armies come together, by reinforcing.

### Reinforcing and swapping

Both are for the active army, and for units on the tiles above, below, left and right of it. New units that can't move yet stay out of both.

- F, or its button, has the army take in units from the adventurer's other armies next to it, as many as
  [fit](#adventurers-and-armies). They go in the order of their positions, walk onto its tile, and get the last positions. This happens in the main phase,
  and takes each of them one tile of their move. The button has a yellow line while the order waits for the main phase, or for an army to
  get next to this one. Pressing it again calls it off.
- G, or its button, has the units in position 1 of two armies change places, and take over each other's position. This happens in the second
  main phase; pressed earlier, it waits for that with a yellow line, and is off if the two aren't next to each other by then. If several
  armies are next to this one, they get a yellow outline, and a click on one picks it. To swap another unit, [rotate](#positions) it to the front first.

An army that has given away all its units is gone. The rules are in `game/reinforce.go`.

An army's weight is that of all its units together, without the adventurer.

### Positions

Everyone in an army has a position, counted from 1, which shows next to them in the adventurer's armies and in
enemy armies. Position 1 is at the front of the tile: up the screen in friendly armies, and down in enemy ones. Units start out in the
order they were recruited, and enemies in the order of the map file. Positions decide who attacks whom in [combat](#combat).

Q and E, or the buttons in the panel, rotate the units of the active army. In an army of three, a turn to the right is
clockwise: the unit in position 2 comes to the front, 3 moves to 2, and 1 goes to 3. A turn to the left is the other way around, so
3 comes to the front. This works at once in every phase but combat, where fights go by the positions at their start. There the button gets a
yellow line, and the units rotate when the phase is over.

### Formation

The units of an army move together, all at the speed of the slowest one. They set off at the same time, and
those in front wait for any who are further back. So the army closes up first, and everyone gets there at
the same time. Only units that can reach a tile next to an enemy in this main phase go there on their own, and new units
stay behind until they can move.

- Following, the whole army stands on one tile, behind or in front of the adventurer. That is the next tile along the path,
  also around corners, or a later one if another army is there.
- Marching or sent to a tile, it gathers on one tile too, as close as it can get if another army is there. The whole army marches to the same end
  point.

Units never leave the sprite path, whatever the command. If the adventurer does, the army gathers on the path tile
closest to it. The rules are in `game/together.go`.

### Catching up

A sign over the last unit of the attached army, or to its left if someone stands above it, shows when the army isn't with the adventurer:

- A yellow sign with two green arrows means that the army is catching up. The arrows point to the adventurer's side.
- A red sign with a white cross means that the army can't get there: no path tile that it can reach is next to the
  adventurer. That is the case when the adventurer is out on the grass, or when a blocked tile, an enemy, or units that
  stay where they are, are in the way. The army waits as close as it can get, and follows again once there is a way.

Neither shows while every unit is in its place, or fights next to the adventurer. This is in `game/pursuit.go`.

### Boots and swords

Small icons below units, and in the panel, show what they are about to do:

- Boots mean that they are marching: they are on their way somewhere, or will be in the next main phase.
- A sword means that they will fight in the next combat phase, or do so in this one. Either they are next to an enemy
  already, or their command takes them there and they have the speed and time to get next to one in the main phase.

An army that will march into a fight has both. Units of one army on the same tile share their icons, which show if any of
them marches or fights. The adventurer can have a sword too, but never boots. At the bottom of the map the icons are next to
the units instead of below them. In the panel, those of the active army are at the end of its first line, and those of everyone friendly on
the selected tile are at the end of the first line about them.

The icons are right as long as the adventurer stays where it is and nobody gets other orders. The game finds out by playing the
movement ahead on a copy, several times a second. This is in `game/outlook.go`.

`entities.json` lists the kinds of entity, under `adventurers`, `armyUnits` and
`enemies`. You play the adventurer named `Hero`, every start point gets the unit named
`Walker`, every enemy is the one named `Dummy`, and the boss is the one named `Red Knight`;
the names are set in `game/entity.go`.

| Field | Meaning |
| --- | --- |
| `name` | What the entity is called; no two in the same list can share a name |
| `spriteSheet` | Its sprite sheet, relative to `entities.json` |
| `health` | More than 0 |
| `armor`, `defense`, `strength`, `attack` | 0 or more |
| `attackSpeed` | `slow`, `normal` or `fast`; see [Combat](#combat) |
| `speed` | Screen pixels moved per tick, more than 0. There are 60 ticks a second. An army needs more than its adventurer to get in front of it |
| `size` | `very small`, `small`, `medium`, `large` or `very large`, drawn at 0.5, 0.75, 1, 1.5 or 2 times the art's size unless `drawScale` says otherwise |
| `drawScale` | Optional, more than 0. How many times the art's size it is drawn at. This changes only how it looks: everyone stands on one tile, however big |
| `weight` | Optional, more than 0. Without it, the entity gets the base weight for its size |

`size` also sets how much of a tile the entity takes up; see [Full tiles](#full-tiles).
`health`, `armor`, `defense`, `strength`, `attack` and `attackSpeed` decide [combat](#combat). The
weight is loaded and shown, but nothing uses it yet.

The base weights start out the same as the space each size takes up, but are set
separately in `game/entity.go`:

| Size | Base weight |
| --- | --- |
| `very small` | 0.5 |
| `small` | 0.75 |
| `medium` | 1 |
| `large` | 1.5 |
| `very large` | 2.75 |

Walkers use `adventurer_sprite_sheet_v1.1.png`, and Knights, in blue with a shield, `knight_sprite_sheet_v1.0.png`. The Dummies have their own straw training dummy in
`dummy_sprite_sheet_v1.0.png`, so that enemies and units are easy to tell apart.

Every sheet needs the same layout as `adventurer_sprite_sheet_v1.1.png`: 32 by 32
frames facing right, in these rows. The game doesn't start if a sheet is too small for them.

| Row | Frames | Animation |
| --- | --- | --- |
| 1 | 13 | Standing |
| 2 | 8 | Running |
| 3, 4, 5 | 10 each | Three attacks, which take turns |
| 6 | 6 | Jumping, not used yet |
| 7 | 4 | Hurt |
| 8 | 7 | Falling. The last frame stays |

## Tests

```sh
go test ./...
```

The tests need a display. On a machine without one, use
`xvfb-run -a go test ./...`.
