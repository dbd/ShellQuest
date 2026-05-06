# Class Resource System and Roll Prompting

## Context

Tactical Mind (Fighter subclass) needs to consume Second Wind's resource mid-roll to optionally add a d10 to a failed ability check. Two things are missing to support this cleanly:

1. **Shared class resource system** — Second Wind's `used`/`uses` live on the feature struct and are invisible to other features. Resources need to live on `ClassProgress` so any feature in the same class can read and share them.
2. **Generic roll prompting** — `roll.Context` is a dice-math primitive and should not carry actor or controller concerns. Roll hooks that need player decisions (Lucky reroll, Tactical Mind spend) need a `Prompter` interface available in the hook context, not on `roll.Context` itself.

This plan also migrates Rage as a final step since it owns the same kind of class resource.

---

## Phase 1: Foundation — `types.Resource` and `types.ResourceKey`

**File:** `internal/domain/types/class.go`

Add:
```go
type ResourceKey string

type Resource struct {
    Used int
    Uses int
}
```

Add `Resources map[ResourceKey]*Resource` to `ClassProgress`:
```go
type ClassProgress struct {
    Class          ClassKey
    Level          int
    KnownSpells    []SpellKey
    PreparedSpells []SpellKey
    Resources      map[ResourceKey]*Resource
}
```

Add resource keys as constants (e.g. `ResourceSecondWind`, `ResourceRage`) alongside other key types.

**Save/load note:** `ClassProgress` is serialized at the actor level. The `Resources` map must be included in that serialization. Features that own a resource drop their `used`/`uses` params from `ToParams` — the resource state now round-trips through `ClassProgress`.

---

## Phase 2: Roll Hook Refactor — `hooks.RollContext`, `Prompter`, `RollActor`

**File:** `internal/domain/hooks/roll.go`

Replace the three bare interfaces with richer types. Remove `*roll.Context` from all roll hook signatures.

Defined in `internal/domain/types/prompt.go` (not hooks — upstream callers need these).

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

For Boolean prompts the caller checks `ctx.Yes` after the call. For multi-choice it checks `ctx.Choice`. `hooks/roll.go` drops its local definitions and the `Prompter` field on `RollContext` uses `types.Prompter`.

// RollActor is the minimal actor interface available inside roll hooks.
type RollActor interface {
    types.ActorIdentity
    GetResource(types.ResourceKey) (*types.Resource, bool)
}

type RollContext struct {
    RollCtx  *roll.Context
    Prompter Prompter
    Actor    RollActor
}

// Hook interfaces — AfterRoll receives the richer context.
// BeforeRoll and ModifyRoll are unchanged for now (they only modify roll math).
type AfterRoll interface {
    AfterRoll(ctx *RollContext)
}
```

**File:** `internal/domain/roll/roll.go`

- Remove `ShouldReroll func(string) bool` field from `Context`
- Fix success calculation: `ctx.Success = ctx.Total >= ctx.DC` (was reading local `total` var)

**File:** `internal/domain/hooks/ctx.go`

Update `RestCtx.Actor` from `types.Progressor` to a new `RestActor` interface that adds `GetResource`:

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

**File:** `internal/domain/feature/manager.go`

Update the `AfterRoll` cache type from `[]hooks.AfterRoll` (old interface) — the struct field name stays the same, the element type changes to the updated interface. No structural change needed.

---

## Phase 3: Actor — `GetResource` Implementation

**File:** `internal/domain/state/actor.go`

Add `GetResource(types.ResourceKey) (*types.Resource, bool)` to the `Actor`. It iterates `a.classes` to find the matching resource:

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

Features never hold a pointer to the resource — they always call `GetResource` through the actor interface on the relevant ctx. The actor satisfies `hooks.RestActor` and `hooks.RollActor` after this change.

---

## Phase 4: Controller — Implement `Prompter`

**Files:** `internal/controller/player.go`, `internal/controller/ai.go`

Both controllers implement `hooks.Prompter`:

- `PlayerController.Prompt(ctx hooks.PromptCtx) bool` — renders the prompt to the TUI and blocks on the player's binary yes/no response via the existing `Send()`/channel mechanism.
- `AIController.Prompt(ctx hooks.PromptCtx) bool` — returns `true` (always use the ability for now).

---

## Phase 5: `resolve/utils.go` — Wire `hooks.RollContext`

**File:** `internal/domain/resolve/utils.go`

`newRollContext` currently returns `*roll.Context`. Change it to build and return `*hooks.RollContext`:

```go
func newRollContext(rollType types.RollType, rng roll.Rng, actors ...Roller) *hooks.RollContext {
    inner := roll.NewContext(rollType, rng)
    hctx := &hooks.RollContext{
        RollCtx: inner,
        // Prompter wired from controller lookup on first actor
        // Actor wired from first actor (implements RollActor)
    }
    for _, a := range actors {
        // wire BeforeRoll, ModifyRoll into inner.BeforeHooks / ModifyHooks as before
        for _, h := range a.AfterRollHooks() {
            inner.AfterHooks = append(inner.AfterHooks, func(r *roll.Context) {
                h.AfterRoll(hctx)
            })
        }
    }
    return hctx
}
```

The `Roller` interface in `resolve/resolve.go` already returns `[]hooks.AfterRoll` — no change needed there; the interface type updates when the hooks package updates.

---

## Phase 6: Lucky Migration

**File:** `internal/domain/feature/species/lucky.go`

Update `AfterRoll` signature and replace `ShouldReroll`:

```go
func (f *Lucky) AfterRoll(ctx *hooks.RollContext) {
    if ctx.RollCtx.RollerID != f.actorID {
        return
    }
    if ctx.RollCtx.RawRoll == 1 {
        if ctx.Prompter.Prompt(hooks.PromptCtx{
            Title:       "Lucky",
            Description: "You rolled a 1. Use Lucky to reroll?",
        }) {
            ctx.RollCtx.Rerolled = true
            ctx.RollCtx.RerolledTrigger = "Lucky"
            ctx.RollCtx.Reroll()
        }
    }
}
```

---

## Phase 7: `Activatable.Use` — Add Context

**File:** `internal/domain/hooks/interfaces.go`

Change `Use()` to `Use(ctx *UseCtx)` on the `Activatable` interface. The resolver has full actor access at the point it calls `Use`, so `UseCtx` carries the actor:

```go
type UseCtx struct {
    Actor ResourceActor
}

type Activatable interface {
    Feature
    ActivationSpec(a types.ActorIdentity) ActivationSpec
    CanActivate(ctx *ActivationCtx) error
    Activate(ctx *ActivationCtx) (ActivationResult, error)
    Use(ctx *UseCtx)
}
```

`ResourceActor` is the same minimal interface used by `RollActor` (ActorIdentity + GetResource) — or reuse `RollActor` directly if the name fits.

Update all existing `Use()` call sites in the resolver to pass a `UseCtx`.

---

## Phase 8: Second Wind Migration

**File:** `internal/domain/feature/class/secondWind.go`

- Remove `used int`, `uses int` fields
- Add `resourceKey types.ResourceKey` field (`types.ResourceSecondWind`)
- `CanActivate`: query `ctx.Actor.GetResource(f.resourceKey)`, check `res.Used < res.Uses`
- `Activate`: unchanged (no resource spend in result)
- `Use(ctx *UseCtx)`: `res, _ := ctx.Actor.GetResource(f.resourceKey); res.Used++`
- `OnRest`: query `ctx.Actor.GetResource(f.resourceKey)`, reset `res.Used`/`res.Uses` directly
- `ToParams`: drop `"used"` and `"uses"` entries (state now lives in `ClassProgress`)

---

## Phase 9: TacticalMind — New Feature

**File:** `internal/domain/feature/class/tacticalMind.go`

```go
type TacticalMind struct {
    id          types.FeatureInstanceID
    actorID     types.ActorID
    resourceKey types.ResourceKey // types.ResourceSecondWind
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
    if !ctx.Prompter.Prompt(hooks.PromptCtx{
        Title:       "Tactical Mind",
        Description: "You failed the check. Expend a Second Wind use to add 1d10?",
    }) {
        return
    }
    res.Used++
    ctx.RollCtx.Total += ctx.RollCtx.Rng.Roll(10)
}
```

Register TacticalMind in the Fighter spec at level 2.

---

## Phase 10: Rage Migration

**File:** `internal/domain/feature/class/rage.go`

Same pattern as Second Wind:
- Remove `used int`, `uses int`; add `resourceKey types.ResourceKey` (`types.ResourceRage`)
- `CanActivate`: query `ctx.Actor.GetResource(f.resourceKey)`, check `res.Used < res.Uses`
- `Activate`: unchanged
- `Use(ctx *UseCtx)`: `res, _ := ctx.Actor.GetResource(f.resourceKey); res.Used++`
- `OnRest`: query `ctx.Actor.GetResource(f.resourceKey)`, reset fields
- `ToParams`: drop `"used"` and `"uses"`

---

## Verification

1. `make test` — all existing tests pass; Lucky still rerolls natural 1s
2. `make build` — no compile errors across all packages
3. Manual: Fighter with Second Wind + Tactical Mind — fail an ability check, get prompted, say yes → roll updated, check succeeds if d10 is sufficient
4. Manual: Second Wind activation still decrements uses; short rest decrements one; long rest resets
5. Manual: Rage still tracks uses correctly across rest boundaries
6. Save/load round-trip: resource state persists through `ClassProgress.Resources`
