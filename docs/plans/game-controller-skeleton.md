# Plan: Game and Controller Skeletons

## Goal

Implement the initial `internal/game` and `internal/controller` packages as skeletons:
enough structure and wiring to run a minimal turn loop with two actors, one player-controlled
and one AI-controlled, exchanging attack intents.

This does **not** include UI rendering, save/load, or net adapters.

---

## Architecture: Client-Server

The game is explicitly client-server, even for local single-player.

```
┌─────────────────────────────────┐     Command      ┌──────────────────────────────────┐
│  Client (TUI / future net)      │ ──────────────►  │  Server (game loop goroutine)    │
│                                 │                  │                                  │
│  Reads snapshots / events       │ ◄──────────────  │  Runs Game, resolvers, reducers  │
└─────────────────────────────────┘    ServerEvent   └──────────────────────────────────┘
```

**Local single-player**: server runs in one goroutine, client in another. They communicate
via a pair of Go channels (`chan Command`, `chan ServerEvent`).

**Future network**: a net adapter goroutine reads commands from a connection and writes to
the same `chan Command` the server already consumes. No changes to game logic required.

---

## Command Flow

```
Client                        Server goroutine
  │                                │
  │  Command{ActorID, Intent}      │
  │ ──────────────────────────►    │  ← server blocks here reading cmds (player turn)
  │                                │    or calls ctrl.NextIntent (AI turn)
  │                          Route(intent) → resolve → Apply(events)
  │                          AdvanceTurn
  │                                │
  │    ServerEvent{Snapshot}       │
  │ ◄──────────────────────────    │
```

The server runs indefinitely. `game.combat` and `game.exploration` determine which phase
is active; the server dispatches accordingly. Only `ServerCtx.Cancel` exits the loop.

---

## Package Responsibilities

| Package | Role |
|---|---|
| `internal/game` | `Game` (state, resolvers, reducers), `Server` (command intake, event output, perpetual turn loop), `CombatState` / `ExplorationState` (phase state) |
| `internal/controller` | `Controller` interface + `TurnCtx` + `ControllerCtx`; `AIController`; `PlayerController` |
| `adapters/net/` *(future)* | Reads commands from wire, writes to `chan Command`; reads `chan ServerEvent`, writes to wire |
| `cmd/dnt-tui/` | Wires channels, spawns goroutines, runs TUI client loop |

Dependency direction: `game` → `controller`. `controller` never imports `game`.

---

## Current Status

### `internal/controller/`

#### `controller.go` ✓
- `Controller` interface: `NextIntent(ControllerCtx, TurnCtx) (intent.Intent, error)`
- `ControllerCtx{Sink trace.Sink}`, `TurnCtx{ActorID, State, Registry}` — correct

#### `player.go` ✓
- Value receiver on `NextIntent`, returns `nil, nil` — correct sentinel behaviour
- `NewPlayer` returns `*PlayerController`; server type-switches on `*PlayerController`

#### `ai.go` — non-determinism intentionally deferred
- Finds first non-self actor, returns `IntentAttack` — correct shape
- Iterates `turn.State.Actors` (a `map`) — random order. Sorting deferred until
  `internal/domain/targeting` and `rules/` exist; those packages will own AI target selection.

---

### `internal/game/`

#### `command.go` ✓
#### `route.go` ✓ — type switch to resolvers; server calls `Apply` after, not `Route` itself
#### `combat.go` ✓ — sort descending, wrap `>=`, round starts at 1, emits `events.TickEffects`

#### `game.go` ✓
- `AddController(id, ctrl controller.Controller)` type-switches on the passed value to
  determine which concrete type to construct; stores result of `NewAI`/`NewPlayer` (pointers).
- `ActorLookup` is a `Game` method returning `(resolve.Combatant, bool)` ✓

#### `apply.go` ✓
- `Apply` — calls `state.Reduce` for each event ✓
- `TickEffects()` dead code removed ✓

#### `server.go` ✓
- Perpetual loop dispatches on `g.mode` (CombatMode / ExplorationMode) ✓
- `runCombatTurn` switches on `*controller.PlayerController` / `*controller.AIController`
  (pointer types) — consistent with what `AddController` stores ✓
- `runExplorationTurn` reads from cmds channel; checks for `"Engage"` event to trigger
  `EndExploration` + `StartCombat` ✓

#### `snapshot.go` ✓
- Populates actors from live state ✓
- `MaxHP: a.MaxHP()` ✓
- `g.combat` / `g.exploration` accessed only inside mode-guarded switch ✓
- `Mode` field carried in snapshot for client use ✓

#### `mode.go` ✓
- `Mode` enum: `CombatMode`, `ExplorationMode`
- `checkTransition()`: combat→exploration when all enemies dead; calls `EndCombat` +
  `StartExploration(playerIDs)` ✓
- `allEnemiesDead()`, `allCombatants()`, `allEnemies()` — uses `rules.IsHostile()` ✓

#### `exploration.go` — typo
- `StartExploration` ✓ — calls `roll.SortedInitiative`, sets `g.exploration`
- **Bug:** `EndExplortation` (misspelled) — rename to `EndExploration`; fix call site in `server.go`

---

### `state/reduce.go` ✓ — `events.TickEffects` wired to `reduceTickEffects`

### `state/reduce_effect.go` ✓
- `reduceTickEffects` implemented: calls `actor.tickEffects()`, removes expired features
  and effects entirely within the state package. No game-layer cascade needed.

### `internal/domain/roll/roll.go` ✓
- `SortedInitiative(as []InitiativeRoller, rng Rng) []ActorID` — d20 + DEX, sorted
  descending (stable, tie-breaks by ActorID). Used by both `StartCombat` and
  `StartExploration`.

---

### `cmd/dnt-tui/` — does not exist

---

## Remaining Work

| File | Work |
|---|---|
| `game/exploration.go` + `game/server.go` | Rename `EndExplortation` → `EndExploration` (typo) |
| `controller/ai.go` | Map iteration is non-deterministic — deferred until `targeting` + `rules` packages exist |
| `cmd/dnt-tui/main.go` | Wire channels, actors, controllers; start server goroutine; stub client loop |

---

## Open Design Questions

### 1. Phase transitions — resolved ✓

`game/mode.go` implements `checkTransition()`, called from `Server.Run` after each turn.

- **Combat → Exploration**: `allEnemiesDead()` post-turn check → `EndCombat()` + `StartExploration(playerIDs)` ✓
- **Exploration → Combat**: `runExplorationTurn` checks for `"Engage"` event kind, calls
  `EndExploration()` + `StartCombat(allCombatants())` — intent-driven, not a post-turn check ✓

### 2. Controller type storage — resolved ✓

`AddController` stores `*PlayerController` / `*AIController` (pointers via `NewAI`/`NewPlayer`).
`runCombatTurn` and `mode.go` both switch on pointer types (`*controller.PlayerController`,
`*controller.AIController`). Consistent throughout.

### 3. `CombatSnapshot` nil safety — resolved ✓

`Snapshot()` uses a `switch g.mode` guard — `s.Combat` is only populated in `CombatMode`,
`s.Exploration` only in `ExplorationMode`. `Snapshot.Mode` tells the client which fields
are valid.

### 4. `reduceTurnEnded` stub

No known game logic required there yet. Leave until a need is identified.

---

## What This Skeleton Excludes

- Reactions (placeholder comment in `route.go`)
- Spell / item / move resolvers (`Route` returns `ErrUnknownIntent` for those)
- Full AI action scoring
- TUI rendering
- Save / load
- Net adapter
