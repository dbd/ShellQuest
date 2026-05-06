# Class Resource System and Roll Prompting

## Context

Tactical Mind (Fighter subclass) needs to consume Second Wind's resource mid-roll to optionally add a d10 to a failed ability check. Two things are missing:

1. **Shared class resource system** — Second Wind's `used`/`uses` live on the feature struct and are invisible to other features. Resources need to live on `ClassProgress` so any feature in the same class can read and share them.
2. **Generic roll prompting** — `roll.Context` is a dice-math primitive and should not carry actor or controller concerns. Roll hooks that need player decisions (Lucky reroll, Tactical Mind spend) need a `Prompter` interface available in the hook context.

This plan also migrates Rage as a final step since it owns the same kind of class resource.

---

## Phase 1: Foundation — Resource types on `ClassProgress` ✓ Done

**File:** `internal/domain/types/class.go`

`ResourceKey`, `Resource{Used, Uses int}`, and `ClassProgress.Resources map[ResourceKey]*Resource` added. `ResourceSecondWind` and `ResourceRage` constants defined.

**File:** `internal/adapters/save/save.go`

`PreparedSpells` and `Resources` deserialization added to the `case map[string]any:` block in `entryToParams`.

---

## Phase 2: Prompt types in `types` package ✓ Done

**File:** `internal/domain/types/prompt.go` (new)

Move `PromptCtx` and `Prompter` out of `hooks/roll.go` into `types` so upstream callers can use them without importing `hooks`.

```go
type PromptCtx struct {
    Title       string
    Description string
    Options     []string
    Choice      int
    Boolean     bool
    Yes         bool
}

type Prompter interface {
    Prompt(*PromptCtx)
}
```

For Boolean prompts: caller sets `Boolean: true`, reads `ctx.Yes` after the call.
For multi-choice: caller populates `Options`, reads `ctx.Choice` after the call.

**File:** `internal/domain/hooks/roll.go`

Remove the now-duplicate `PromptCtx`, `PromptResult`, and `Prompter` definitions.

**Verification:** `make build-internal`

---

## Phase 3: Hooks refactor — `hooks.RollContext` and `RestActor`

**File:** `internal/domain/hooks/roll.go`

Replace the three bare roll hook interfaces. `BeforeRoll` and `ModifyRoll` are unchanged (they only modify roll math). `AfterRoll` receives the richer `RollContext`:

```go
type RollActor interface {
    types.ActorIdentity
    GetResource(types.ResourceKey) (*types.Resource, bool)
}

type RollContext struct {
    RollCtx  *roll.Context
    Prompter types.Prompter
    Actor    RollActor
}

type AfterRoll interface {
    AfterRoll(ctx *RollContext)
}
```

**File:** `internal/domain/hooks/ctx.go`

Update `RestCtx.Actor` from `types.Progressor` to a new `RestActor` interface that adds `GetResource`. Second Wind and Rage need it in `OnRest`:

```go
type RestActor interface {
    types.Progressor
    GetResource(types.ResourceKey) (*types.Resource, bool)
}

type RestCtx struct {
    Actor    RestActor
    LongRest bool
}
```

**File:** `internal/domain/roll/roll.go`

- Remove `ShouldReroll func(string) bool` field from `Context`
- Fix: `ctx.Success = ctx.Total >= ctx.DC` (was reading local `total` var, ignoring AfterHook modifications)

**File:** `internal/domain/feature/manager.go`

The `AfterRoll` cache field type updates automatically with the interface change. No structural change.

**Verification:** `make build-internal` — compile errors will surface all call sites that need updating.

---

## Phase 4: Actor — `GetResource` implementation

**File:** `internal/domain/state/actor.go`

Implement `GetResource` by iterating `a.classes`:

```go
func (a *Actor) GetResource(key types.ResourceKey) (*types.Resource, bool) {
    for _, cp := range a.classes {
        if r, ok := cp.Resources[key]; ok {
            return r, true
        }
    }
    return nil, false
}
```

The actor now satisfies both `hooks.RollActor` and `hooks.RestActor`. Features never hold a resource pointer — they always query through the ctx actor.

**Verification:** `make build-internal`

---

## Phase 5: Controller — implement `types.Prompter`

**Files:** `internal/controller/player.go`, `internal/controller/ai.go`

Both controllers implement `types.Prompter`:

- `PlayerController.Prompt(ctx *types.PromptCtx)` — renders the prompt via the TUI and blocks on the player's response using the existing `Send()`/channel mechanism. Sets `ctx.Yes` for Boolean prompts or `ctx.Choice` for multi-choice.
- `AIController.Prompt(ctx *types.PromptCtx)` — sets `ctx.Yes = true` / `ctx.Choice = 0` (always use for now).

**Verification:** `make build-internal`

---

## Phase 6: Resolve — wire `hooks.RollContext`

**File:** `internal/domain/resolve/utils.go`

`newRollContext` builds a `hooks.RollContext` instead of a raw `*roll.Context`. The controller is looked up via `ctx.ControllerLookup` and wired as `Prompter`; the first actor is wired as `RollActor`. AfterRoll hooks are wrapped as closures over `hctx`:

```go
func newRollContext(rollType types.RollType, rng roll.Rng, actors ...Roller) *hooks.RollContext {
    inner := roll.NewContext(rollType, rng)
    hctx := &hooks.RollContext{RollCtx: inner}
    for _, a := range actors {
        for _, h := range a.BeforeRollHooks() {
            inner.BeforeHooks = append(inner.BeforeHooks, h.BeforeRoll)
        }
        for _, h := range a.ModifyRollHooks() {
            inner.ModifyHooks = append(inner.ModifyHooks, h.ModifyRoll)
        }
        for _, h := range a.AfterRollHooks() {
            inner.AfterHooks = append(inner.AfterHooks, func(*roll.Context) {
                h.AfterRoll(hctx)
            })
        }
    }
    return hctx
}
```

**Note:** Callers of `newRollContext` that previously used `rollCtx.RollD20()` now call `hctx.RollCtx.RollD20()`.

**Verification:** `make test`

---

## Phase 7: `Activatable.Use` — add `UseCtx`

**File:** `internal/domain/hooks/interfaces.go`

Change `Use()` to `Use(ctx *UseCtx)`. The resolver has full actor access at call time:

```go
type UseCtx struct {
    Actor RollActor // reuses the minimal interface: ActorIdentity + GetResource
}

type Activatable interface {
    Feature
    ActivationSpec(a types.ActorIdentity) ActivationSpec
    CanActivate(ctx *ActivationCtx) error
    Activate(ctx *ActivationCtx) (ActivationResult, error)
    Use(ctx *UseCtx)
}
```

Update all `Use()` call sites in the resolver to pass a `UseCtx`.

**Verification:** `make build-internal` — compile errors surface all implementors.

---

## Phase 8: Lucky migration

**File:** `internal/domain/feature/species/lucky.go`

Update `AfterRoll` signature. Replace `ctx.ShouldReroll` with a Boolean prompt:

```go
func (f *Lucky) AfterRoll(ctx *hooks.RollContext) {
    if ctx.RollCtx.RollerID != f.actorID {
        return
    }
    if ctx.RollCtx.RawRoll == 1 {
        p := &types.PromptCtx{
            Title:       "Lucky",
            Description: "You rolled a 1. Use Lucky to reroll?",
            Boolean:     true,
        }
        ctx.Prompter.Prompt(p)
        if p.Yes {
            ctx.RollCtx.Rerolled = true
            ctx.RollCtx.RerolledTrigger = "Lucky"
            ctx.RollCtx.Reroll()
        }
    }
}
```

**Verification:** `make test` — existing Lucky tests pass.

---

## Phase 9: Second Wind migration

**File:** `internal/domain/feature/class/secondWind.go`

- Remove `used int`, `uses int` fields; add `resourceKey types.ResourceKey` (`types.ResourceSecondWind`)
- `CanActivate`: `ctx.Actor.GetResource(f.resourceKey)` → check `res.Used < res.Uses`
- `Activate`: unchanged
- `Use(ctx *UseCtx)`: `res, _ := ctx.Actor.GetResource(f.resourceKey); res.Used++`
- `OnRest`: `ctx.Actor.GetResource(f.resourceKey)` → reset `res.Used = 0` / recompute `res.Uses`
- `ToParams`: drop `"used"` and `"uses"` entries

**Verification:** `make test` — activation and rest behavior unchanged.

---

## Phase 10: TacticalMind — new feature

**File:** `internal/domain/feature/class/tacticalMind.go`

```go
type TacticalMind struct {
    id          types.FeatureInstanceID
    actorID     types.ActorID
    resourceKey types.ResourceKey
}

func (f *TacticalMind) AfterRoll(ctx *hooks.RollContext) {
    if ctx.RollCtx.RollerID != f.actorID {
        return
    }
    if ctx.RollCtx.Type != types.RollTypeAbilityCheck {
        return
    }
    if ctx.RollCtx.Total >= ctx.RollCtx.DC {
        return
    }
    res, ok := ctx.Actor.GetResource(f.resourceKey)
    if !ok || res.Used >= res.Uses {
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
    ctx.RollCtx.Total += ctx.RollCtx.Rng.Roll(10)
}
```

Register TacticalMind in the Fighter spec at level 2.

**Verification:** `make test`

---

## Phase 11: Rage migration

**File:** `internal/domain/feature/class/rage.go`

Same pattern as Second Wind:
- Remove `used int`, `uses int`; add `resourceKey types.ResourceKey` (`types.ResourceRage`)
- `CanActivate`: `ctx.Actor.GetResource(f.resourceKey)` → check `res.Used < res.Uses`
- `Activate`: unchanged
- `Use(ctx *UseCtx)`: `res, _ := ctx.Actor.GetResource(f.resourceKey); res.Used++`
- `OnRest`: query and reset via `ctx.Actor.GetResource(f.resourceKey)`
- `ToParams`: drop `"used"` and `"uses"`

**Verification:** `make test` — rage activation, use count, and rest behavior unchanged.

---

## End-to-end verification

1. `make test` — all existing tests pass
2. `make build` — no compile errors
3. Manual: Fighter with Second Wind + Tactical Mind — fail an ability check, get prompted, yes → d10 added, potentially succeeds
4. Manual: Second Wind activation decrements uses; short rest decrements one; long rest resets
5. Manual: Rage tracks uses correctly across rest boundaries
6. Save/load round-trip: resource state persists through `ClassProgress.Resources`
