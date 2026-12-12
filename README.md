# Satisfactory Megafactory

> [!WARNING]
> The tool is in heavy development and is not ready to be used yet.

This repo contains a tool used to plan the Megafactory.
The goal of this tool is to help prepare designs for Satisfactory using the "Megafactory" approach.
With this, the amount of factory building is kept to the minimum.

Each Megafactory will have a fixed amount of inputs which will be fed ores directly.
Like in this example, the east side of this Megafactory have 36 inputs.

![Input example](doc/img/megafactory-east-inputs.png)

Each input supports up to 4 belts.

> [!NOTE]
> As a pure node with Miner Mk3 and Conveyor Belt Mk6 is able to handle 1200/m items, you should always try to maximize capacity of belts.
> To do that, keep one belt per pure node. Merge two normal nodes into one belt. And merge 4 impure nodes into one belt.

![Input port example](doc/img/megafactory-input-ports.png)

Once connected, these ports are transported on a floor for processing using conveyor lifts.

![Floor port example](doc/img/megafactory-floor-ports.png)

A floor is then dedicated to the procssing of one recipe.
The floor is composed of several production lines.
These production lines take their input from the conveyor lifts and will output in another conveyor lift.

Here is a simple example of one production line with the following parameters:
* Input item: 120 Iron Ingot/s
* Output item: 80 Iron Plate/s
* Input location: Input North, Position 1, Port Outer Right
* Output location: Input North, Position 4, Port Outer Right

![Production line example](doc/img/megafactory-production-line.png)

## Why use this design

This approach brings several advantages compared to the more "organic" approch:
* Each floor builds only one item and therefore is easy to find (even more with elevators and floor naming)
* Production lines can scale with time (like from North to South in the previous example) to match Conveyor Belts and Miner upgrades
* As each output is dedicated to only one input, it is easy to find bottlenecks

## Here comes the tool

As every FICSIT pioneers, I started my design with pen and paper.
I quickly completed with Google Sheets in parallel.

![Megafactory old sheet](doc/img/sheet.png)

Now the sheet is starting to show its limits, and it is time for an absolute overkill solution.
The goal of this tool is improve what was in the sheet (like having belt speeds) but also add functionnality hardly doable before.
Like having a floor plan of each level.
Or having an overall view of all Conveyor Lifts to be able to determine the best to use for a new production line.

![Tool production line example](doc/img/tool-floor-view.png)

### How the tool models it

- **Megafactory**: a name, a number of positions on each side (north, east, south, west), how each side is numbered, and a default belt tier.
- **Port**: one belt slot on the outside of the building: a side, a position and a slot (`LL` lower left, `LR` lower right, `HL` higher left, `HR` higher right), written like `N1·LL`.
  A conveyor lift runs through every level, so ports are shared by the whole building.
  Slot names are read on the floor / ceiling from inside: `HL HR` above, `LL LR` below.
- **Production level**: runs one recipe on a number of machines (plus a clock speed).
  Its inputs and outputs come from the recipe; each one is bound to a port.
  Example: level 2 reads Iron Ingot from `N1·LL` and writes Iron Plate to `E2·HR`.
- **I/O level** (usually one or two): runs no recipe. Every port wired on it runs from its shaft to an opening in the outer wall.
  Each port is wired on exactly one I/O level: by side (by default the lowest I/O level), with overrides per position.
  Seen from outside, the wall mirrors left and right: `HR HL` above, `LR LL` below (`HL` is seen higher right, `LL` lower right…).
- **Feed**: raw resources from miners outside (tier, node purity, count, clock) written to a port; they come in through its wall opening.
- **Export**: a port whose items leave the building through its wall opening.
- A port has exactly one source (a level output or a feed) and any number of readers.

From this the tool computes the rate of every flow, the supply, demand and belt load of every port, and lists the issues:
short supply, inputs or outputs without a port, a port read but never written, the wrong item on a port, two sources on one port, belts over capacity, ports removed from the factory, a wall opening used both ways, and feeds or exports without an I/O level.

The overview draws the ports as a square top view for small factories, and as one band per side once a side has more than 16 positions (a toggle switches between both).
Bands read 1 → n from left to right, or each band switches to the outside view: positions in the order seen standing in front of that wall, slots mirrored.
Compass letters at both ends of a band tell which corner is which.
Ports can be highlighted by item, by issue or when free, and each side opens in a detailed side view.

### To Do

- [x] Allow multiple Megafactory
- [x] CRUD on levels, ports and feeds
- [x] Compute input and output speed per level and per port
- [x] Render floor plan with lift usage
- [ ] Pipes for fluids (fluids are planned like items, without capacity check)
- [ ] Propagate a short input to the levels downstream
- [ ] Belt tier per port

## Development

Tooling (Go, [Task](https://taskfile.dev) and [Air](https://github.com/air-verse/air)) is managed by [mise](https://mise.jdx.dev):

```sh
mise install   # install pinned tools
task dev       # live-reload dev server, open http://localhost:8081
task build     # build ./tmp/megafactory
task test      # vet and run the tests
```

The server listens on `$PORT` (default 8080) and stores its data in `megafactory.db`, or in the file named by `$MEGAFACTORY_DB`.
Opening a database from the old floor / IO model drops those tables: there is no migration.

Code layout:

- `internal/models`: database models and the port, side and numbering types
- `internal/planner`: computes flows, balances and issues (pure, unit tested)
- `internal/catalog`: game data (items, recipes) cached in memory
- `internal/store`: opening, migrating and loading the database
- `internal/seed`: the static game data
- `internal/web`: pages and forms (Go templates, enhanced with htmx)
- `web/templates`, `web/assets`: templates, CSS, JS and item images
