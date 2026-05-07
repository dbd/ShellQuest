# Class Resource System and Roll Prompting

## Context

Tactical Mind (Fighter subclass) needs to consume Second Wind's resource mid-roll to optionally add a d10 to a failed ability check. Two things were missing:

1. **Shared class resource system** — Second Wind's `used`/`uses` live on the feature struct and are invisible to other features. Resources need to live on `ClassProgress` so any feature in the same class can read and share them.
2. **Generic roll prompting** — `roll.Context` is a dice-math primitive and should not carry actor or controller concerns. Roll hooks that need player decisions (Lucky reroll, Tactical Mind spend) need a `Prompter` interface available in the hook context.

This plan also migrates Rage as a final step since it owns the same kind of class resource.

---

## Completed

- **Phase 1** — `ResourceKey`, `Resource{Used, Uses int}`, `ClassProgress.Resources` in `types/class.go`; save deserialization updated in `adapters/save/save.go`.
- **Phase 2** — `PromptCtx` and `Prompter` in `types/prompt.go`.
- **Phase 3** — Roll hook refactor: named `roll.BeforeRoll / ModifyRoll / AfterRoll` func types; `hooks.BeforeRoll / ModifyRoll / AfterRoll` interfaces returning those func types; `hooks.RollContext{RollCtx, Prompter, Actor}`; `hooks.RollActor` interface; `feature/manager.go` cache types updated.
- **Phase 4** — `Actor.GetResource` implemented in `state/actor.go`.
- **Phase 5 (partial)** — `AIController.Prompt` done. `PlayerController.Prompt` stubbed (needs channel wiring — see steps 2/3 below).
- **Phase 6** — `resolve/utils.go` `newRollContext` wires `hooks.RollContext` with Prompter and Actor; appends returned funcs to `roll.Context` hook slices.
- **Phase 8** — Lucky migrated to new `AfterRoll(*hooks.RollContext) roll.AfterRoll` pattern.

---

## Remaining steps

Each step must independently pass `make build-internal` (or `make test` where noted). Minimum package scope per step.

---

### 1 — Fix RecklessAttacking (1 file: `feature/effects`)

**File:** `internal/domain/feature/effects/recklessAttacking.go`

Current `BeforeRoll(ctx *roll.Context) error` has the old signature and silently fails to satisfy `hooks.BeforeRoll`. Change to:

```go
func (f *RecklessAttacking) BeforeRoll(ctx *hooks.RollContext) roll.BeforeRoll {
    return func(rctx *roll.Context) {
        if rctx.Type == types.RollTypeAttack {
            rctx.Advantage = true
        }
    }
}
```

Remove `roll` import; add `hooks` import. **Verification:** `make build-internal`

---

### 2 — PlayerController.PromptFunc (1 file: `controller`)

**File:** `internal/domain/controller/player.go`

Add `PromptFunc func(*types.PromptCtx)` to the struct. Wire `Prompt`:

```go
func (c PlayerController) Prompt(p *types.PromptCtx) {
    if c.PromptFunc != nil {
        c.PromptFunc(p)
    }
}
```

`NewPlayer` signature unchanged — the game server sets `PromptFunc` after construction (same pattern as `RerollFunc`). **Verification:** `make build-internal`

---

### 3 — EventPrompt + server wiring (intent + game)

Follows the same pattern as `EventReroll` / `IntentReroll`.

**`internal/domain/intent/`** — add `IntentPromptResponse`:

```go
type IntentPromptResponse struct {
    Yes    bool
    Choice int
}

func (i IntentPromptResponse) Name() string { return "prompt_response" }
```

**`internal/game/command.go`** — add event type and struct:

```go
EventTypePrompt event = iota  // after EventTypeModifyRoll

type EventPrompt struct {
    EventSnapshot
    Prompt types.PromptCtx
}

func (e EventPrompt) Type() event { return EventTypePrompt }
```

**`internal/game/server.go`** — add `sendPrompt`, mirroring `sendReroll`:

```go
func (s *Server) sendPrompt(actorID types.ActorID, p *types.PromptCtx) {
    s.events <- EventPrompt{EventSnapshot: EventSnapshot{Snapshot: s.snap}, Prompt: *p}
    i := <-s.playerInputs[actorID]
    if resp, ok := i.(intent.IntentPromptResponse); ok {
        p.Yes = resp.Yes
        p.Choice = resp.Choice
    }
}
```

In `NewServer`, alongside `RerollFunc` wiring:

```go
pc.PromptFunc = func(p *types.PromptCtx) { s.sendPrompt(id, p) }
```

The TUI receives `EventPrompt`, shows the prompt, and responds via `CommandIntent{Intent: IntentPromptResponse{...}}`. **Verification:** `make build-internal`

---

### 4 — `Activatable.Use(ctx *UseCtx)` (hooks + state + feature/class + testutil)

This is the atomic step — interface change breaks all implementors simultaneously.

**`internal/domain/hooks/interfaces.go`**

```go
type UseCtx struct {
    Actor RollActor // ActorIdentity + GetResource — enough to query resources
}

type Activatable interface {
    Feature
    ActivationSpec(a types.ActorIdentity) ActivationSpec
    CanActivate(ctx *ActivationCtx) error
    Activate(ctx *ActivationCtx) (ActivationResult, error)
    Use(ctx *UseCtx)
}
```

**`internal/domain/state/reduce_feature.go`**

```go
f.Use(&hooks.UseCtx{Actor: a})
```

Add `hooks` import.

**`internal/domain/feature/class/secondWind.go`, `rage.go`, `actionSurge.go`, `recklessAttack.go`**

Update `Use()` to `Use(ctx *hooks.UseCtx)`. Keep existing field-based behavior for now (`f.used += 1` etc.) — migration is a separate step.

**`internal/testutil/features.go`**

```go
func (s *StubActivatable) Use(ctx *hooks.UseCtx) {}
```

**Verification:** `make build-internal`

---

### 5 — Second Wind migration (feature/class, possibly specs/class)

**File:** `internal/domain/feature/class/secondWind.go`

- Remove `used int`, `uses int` fields from the struct.
- `CanActivate`: `res := ctx.Actor.GetResource(types.ResourceSecondWind); if res == nil || res.Used >= res.Uses { return fmt.Errorf("second wind: no uses remaining") }`
- `Use(ctx *UseCtx)`: `if res := ctx.Actor.GetResource(types.ResourceSecondWind); res != nil { res.Used++ }`
- `OnRest`:
  ```go
  res := ctx.Actor.GetResource(types.ResourceSecondWind)
  if res == nil { return nil } // resource not initialized — short-circuit
  cl := ctx.Actor.ClassLevel(types.ClassKeyFighter)
  if ctx.LongRest {
      res.Uses = [20]int{2, 2, 2, 3, 3, 3, 3, 3, 3, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4}[cl]
      res.Used = 0
  } else {
      if res.Used > 0 { res.Used-- }
  }
  ```
- `ToParams`: drop `"used"` and `"uses"` entries.

**Initialization note:** `ClassProgress.Resources[ResourceSecondWind]` must be initialized before `OnRest` fires. Ensure the class spec builder (in `specs/class/fighter.go` or wherever new actors are built) sets this entry. `GetResource` returns nil for uninitialized resources; `OnRest` nil-guards and is a no-op in that case.

**Verification:** `make test`

---

### 6 — TacticalMind new feature (feature/class + specs/class)

**New file:** `internal/domain/feature/class/tacticalMind.go`

```go
type TacticalMind struct {
    id      types.FeatureInstanceID
    actorID types.ActorID
}

func (f *TacticalMind) AfterRoll(ctx *hooks.RollContext) roll.AfterRoll {
    return func(rc *roll.Context) {
        if rc.RollerID != f.actorID {
            return
        }
        if rc.Type != types.RollTypeAbilityCheck {
            return
        }
        if rc.Total >= rc.DC {
            return
        }
        res := ctx.Actor.GetResource(types.ResourceSecondWind)
        if res == nil || res.Used >= res.Uses {
            return
        }
        p := &types.PromptCtx{
            Title:       "Tactical Mind",
            Description: "You failed the check. Expend a Second Wind use to add 1d10?",
            Boolean:     true,
        }
        ctx.Prompter.Prompt(p)
        if !p.Yes {
            return
        }
        res.Used++
        rc.Total += rc.Rng.Roll(10)
        rc.Success = rc.Total >= rc.DC
    }
}
```

Register TacticalMind in the Fighter spec at level 2. **Verification:** `make test`

---

### 7 — Rage migration (feature/class)

**File:** `internal/domain/feature/class/rage.go`

Same pattern as step 5:
- Remove `used`, `uses` fields.
- `CanActivate`: `GetResource(ResourceRage)` → check `res.Used < res.Uses`.
- `Use(ctx *UseCtx)`: `res.Used++`.
- `OnRest`: update resource pointer; nil-guard.
- `ToParams`: drop `"used"` and `"uses"`.

Initialization: the Barbarian class spec must initialize `ClassProgress.Resources[ResourceRage]`. **Verification:** `make test`

---

## End-to-end verification

1. `make test` — all tests pass
2. Manual: Fighter with Second Wind + Tactical Mind — fail an ability check, get prompted, yes → d10 added
3. Manual: Second Wind activation decrements uses; short rest decrements one; long rest resets
4. Manual: Rage tracks uses correctly across rest boundaries
5. Save/load round-trip: resource state persists through `ClassProgress.Resources`
