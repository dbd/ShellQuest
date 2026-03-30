# Roll Hooks Wiring Plan

## Context

Roll hooks (BeforeRoll, ModifyRoll, AfterRoll) are fully indexed by the feature manager and
exposed on Actor but never invoked. Resolvers call `roll.ExecuteD20()` without running any
hooks. This blocks features like Bless (ModifyRoll), Bardic Inspiration (ModifyRoll), and
Halfling Lucky (AfterRoll + optional reroll decision).

This plan also moves `controller` into `domain/` because `CanReroll` is a functional dependency
— it directly affects game outcomes. Functional dependencies must be explicit in the import
graph; hiding them behind a local interface (like `Combatant`) is appropriate only for
observational or structural concerns, not load-bearing decisions.

---

## Decisions

| Question | Decision |
|---|---|
| Where hooks are called | In each resolver (attack, saves, ability checks) — matches existing comment |
| AfterRoll signature | `AfterRoll(ctx RollCtx, result RollResult)` |
| Optional reroll signal | `RollCtx.CanReroll(reason string) bool` — calls controller; sets reroll flag iff approved |
| Roll type filter | `RollCtx.RollType() types.RollType` — hooks imports types, not roll |
| Decision maker | `controller.Controller` gains `CanReroll(reason string) bool`; `resolve.Ctx` gets `ControllerLookup` |
| AI reroll | `AIController.CanReroll` returns true (Halfling Lucky has no resource cost) |
| Player reroll | `PlayerController` holds an injected `func(string) bool`; server provides closure over `s.events`/`s.intents` at construction |
| controller location | Moved to `domain/controller/` — functional dependency must be explicit in the import graph |

---

## Design

### Package change: controller → domain/controller

`controller` moves from `internal/controller` to `internal/domain/controller`.

`controller` has a *functional* dependency from the domain: `CanReroll` directly affects roll
outcomes. This is categorically different from `trace`, where every `sink.Emit` call could be
removed with no change to game state. Functional dependencies must be represented explicitly in
the import graph — hiding them behind a local interface in `resolve` would be technically
correct but architecturally dishonest.

Placing `controller` in `domain/` makes the dependency explicit: `resolve` imports
`domain/controller` the same way it imports `domain/hooks` or `domain/rules`.

### controller.Controller interface addition

```go
type Controller interface {
    ID() types.ActorID
    NextIntent(ctx ControllerCtx, turn TurnCtx) (intent.Intent, error)
    CanReroll(reason string) bool  // NEW
}
```

- `AIController.CanReroll`: returns `true`
- `PlayerController`: holds `canRerollFn func(string) bool` injected at construction;
  `CanReroll` delegates to it (returns false if nil)

The server constructs `PlayerController` with a closure over `s.events` and `s.intents`:

```go
ctrl := controller.NewPlayerController(actorID, func(reason string) bool {
    s.events <- EventOptionalReroll{Reason: reason}
    cmd := <-s.intents
    if r, ok := cmd.(CommandOptionalReroll); ok {
        return r.Accept
    }
    return false
})
```

`PlayerController` never imports `game` types — the fn is injected as a primitive callback.

### RollCtx interface additions

`internal/domain/hooks/roll.go`

```go
type RollCtx interface {
    SetAdvantage()
    SetDisadvantage()
    AddFlatBonus(bonus int)
    GetRawRoll() int
    IsCancelled()
    RollType() types.RollType               // hooks imports types, NOT roll
    CanReroll(reason string) bool           // calls controller; sets reroll flag iff approved
}
```

`SetForceReroll()` is removed from the interface. Rerolls happen only through `CanReroll`.

### roll.Context additions

`internal/domain/roll/roll.go`

- `canRerollFn func(string) bool` — unexported; set by the resolver via `SetCanReroll`
- `RollType() types.RollType` — returns `ctx.Type` (after type moves to `types`)
- `CanReroll(reason string) bool` — calls `canRerollFn`; if true, sets `wantsReroll`; returns decision
- `WantsReroll() bool`, `ClearReroll()` — read/reset by resolver reroll loop
- `SetCanReroll(fn func(string) bool)` — called by attack.go after ControllerLookup

`roll` does NOT import `controller` — the fn is a plain function type.

`ExecuteD20` loses its internal `ForceReroll` block. The reroll loop lives in the resolver.

### resolve.Ctx addition

```go
type Ctx struct {
    // existing fields ...
    ControllerLookup func(id types.ActorID) (controller.Controller, bool)  // NEW
}
```

`game.resolveCtx()` wires this from `g.controllers`.

### Resolver loop (attack.go)

```
1. Build roll.Context with StatModifier, FlatBonus, DC, RollType
2. Lookup controller via ctx.ControllerLookup(attacker.ID())
3. rollCtx.SetCanReroll(ctrl.CanReroll)
4. for _, h := range attacker.BeforeRollHooks()  { h.BeforeRoll(rollCtx) }
5. for _, h := range attacker.ModifyRollHooks()  { h.ModifyRoll(rollCtx) }
6. rollResult = roll.ExecuteD20(rollCtx)
7. for _, h := range attacker.AfterRollHooks()   { h.AfterRoll(rollCtx, rollResult) }
8. if rollCtx.WantsReroll() {
       rollCtx.ClearReroll()
       rollResult = roll.ExecuteD20(rollCtx)   // AfterRoll does not run again
   }
9. continue with rollResult
```

### Lucky feature (future — this wiring enables it)

```go
func (l *Lucky) AfterRoll(ctx hooks.RollCtx, result hooks.RollResult) {
    if result.IsNatural1() {
        ctx.CanReroll("Lucky")  // asks controller; sets reroll flag only if accepted
    }
}
```

---

## Implementation Steps

Each step must leave `make build` and `make test` passing.

### ~~Step 1 — Move `roll.Type` to `types`~~ ✓ DONE

`types.RollType` already exists in `internal/domain/types/roll.go` with all constants and `String()`. `roll.go` already uses `types.RollType` throughout. No local type remains in the roll package.

---

### Step 2 — Move `controller` to `domain/controller`

**Files:** `internal/domain/controller/` (new location), all importers of `internal/controller`

- Move all files from `internal/controller/` to `internal/domain/controller/`
- Update import paths in `internal/game/` and any other importers
- Update `docs/README.md` package tree and dependency rules
- No behavior change

`make test` passes.

---

### Step 3 — Add `CanReroll` to `controller.Controller`

**Files:** `internal/domain/controller/controller.go`, `internal/domain/controller/ai.go`, `internal/domain/controller/player.go`

- Add `CanReroll(reason string) bool` to the `Controller` interface
- `AIController.CanReroll`: returns `true`
- `PlayerController`: add `canRerollFn func(string) bool` field; `NewPlayerController` signature gains the fn parameter; `CanReroll` delegates (returns false if nil)
- Update all `PlayerController` construction sites in `internal/game/` to pass nil for now (fn wired in step 7)

`make test` passes.

---

### Step 4 — Extend `hooks.RollCtx` + `roll.Context` (additive)

**Files:** `internal/domain/hooks/roll.go`, `internal/domain/roll/roll.go`, `internal/domain/roll/roll_test.go`

- `hooks.RollCtx`: add `RollType() types.RollType` and `CanReroll(reason string) bool`; remove `SetForceReroll()`
- `roll.Context`: add `canRerollFn`, `wantsReroll`, `RollType()`, `CanReroll()`, `WantsReroll()`, `ClearReroll()`, `SetCanReroll()`
- Keep `ForceReroll bool`, `SetForceReroll()` method, and the ForceReroll block in `ExecuteD20` — removed in step 6
- roll_test.go: update `SetForceReroll` test (it calls via `*roll.Context` directly, not interface — still compiles); add tests for new methods

`make test` passes.

---

### Step 5 — Change `AfterRoll` signature

**Files:** `internal/domain/hooks/roll.go`, `internal/domain/feature/feature_test.go`, `internal/testutil/managers.go`

- `hooks.AfterRoll`: change to `AfterRoll(ctx RollCtx, result RollResult)`
- Update `fullFeature.AfterRoll` in feature_test.go
- Update mock in testutil/managers.go

`make test` passes.

---

### Step 6 — Add roll hooks to `Combatant`; add `ControllerLookup` to `resolve.Ctx`

**Files:** `internal/domain/resolve/resolve.go`, `internal/game/game.go`, test mocks in `internal/domain/resolve/`

- `resolve.Combatant`: add `BeforeRollHooks() []hooks.BeforeRoll`, `ModifyRollHooks() []hooks.ModifyRoll`, `AfterRollHooks() []hooks.AfterRoll`
- `resolve.Ctx`: add `ControllerLookup func(id types.ActorID) (controller.Controller, bool)`
- `game.resolveCtx()`: wire `ControllerLookup` from `g.controllers`
- Update test mock Combatants in resolve/ to add stub hook methods returning nil

`make test` passes. attack.go not yet wired — this step only extends interfaces.

---

### Step 7 — Wire hooks in attack.go; reroll loop; inject canRerollFn; add events

**Files:** `internal/domain/resolve/attack.go`, `internal/domain/roll/roll.go`, `internal/domain/roll/roll_test.go`, `internal/game/command.go`, `internal/game/server.go`

- `attack.go`: lookup controller, call `rollCtx.SetCanReroll(ctrl.CanReroll)`; call BeforeRoll, ModifyRoll before ExecuteD20; call AfterRoll after; reroll loop
- `roll.go`: remove `ForceReroll bool`, `SetForceReroll()`, and ForceReroll block from ExecuteD20
- `roll_test.go`: remove `TestExecuteD20_ForceReroll` and SetForceReroll assertion; add reroll-via-CanReroll test
- `command.go`: add `EventOptionalReroll{Reason string}` and `CommandOptionalReroll{Accept bool}`
- `server.go`: construct PlayerController with canRerollFn closure over `s.events`/`s.intents`

`make test` passes. End-to-end Lucky reroll prompt now works.

---

## Verification

- `make test` passes after every step
- After step 7: attack with no roll-hook features → identical outcome to before
- After step 7: AI actor with Lucky rolls a 1 → `AIController.CanReroll` returns true → reroll automatic
- After step 7: player rolls a 1 with Lucky → `EventOptionalReroll` sent to client → decline → 1 stands; accept → reroll used, AfterRoll not called again
