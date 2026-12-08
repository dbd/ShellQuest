# Plan: SRD Action Economy — Extra Attack, Dash, Server-Sent Options

## Context

The turn budget tracks things the SRD action economy does not have. `types.CostAttack` and `TurnBudget.AttacksUsed` model "an attack" as a cost beside the action, `rules.MaxAttacks` hard-codes Action Surge's extra attack, and nothing can express Extra Attack or Dash. The client also decides what is affordable by running `rules.HasAttack` and `rules.CanCast` on its own frame, which has no features, and it sends the cost it thinks an attack or cast has.

Per SRD 5.2.1: a turn is movement up to Speed plus one action; a Bonus Action exists only when something grants it; one Reaction per round. The Attack action is one attack; Extra Attack makes it two; Dash is an action that adds Speed to the turn's movement.

Target state:

- `TurnBudget` holds only the SRD economy: `ActionsUsed []ActionType`, `BonusActionUsed`, `ReactionUsed`, `MovementUsed`.
- A feature that lets the actor attack or move beyond the base turn implements a usage hook that returns a bool, and tracks its own use on itself. Nothing is added to the budget for it.
- The server sends the acting player every option it has, each with its cost and the reason it is unavailable. The client stops evaluating the economy.
- Intents carry no cost. The resolver takes the cost from the rules.

Constraints to respect:

- One mutation path. Feature state changes only in the reducer: through `Use`, called by `reduceActivateFeature`, or through `OnEvent` (`internal/domain/state/reduce.go:35`). Usage hooks are side-effect-free, like `CanActivate`.
- The move resolver enforces no movement limit today and must not start to: exploration uses the same intent.
- No new server checks beyond what a resolver needs to pick what to spend.

Prior art to follow:

- `internal/domain/feature/levelup.go` — a feature with `used` saved in `ToParams` and set in `Use`.
- `internal/domain/feature/effects/shielded.go` — `OnEvent` reacting to the owner's `events.TurnStarted`.
- `internal/domain/controller/options.go` — `ActivationOptions`, server-computed options with an `Unavailable` reason, sent by `PlayerController.Act` before every intent.
- `intent.IntentSpellAttack` — an internal intent whose cost was paid by whatever scheduled it.

Known limits this plan keeps on purpose:

- **Player movement is not capped.** The server sends a Move option, but the TUI does not consult it and the move resolver rejects nothing, so a player can walk past base movement and Dash in combat. Only the AI respects the allowance.
- **A cover is not checked against incapacitation or 0 hit points.** A free cover such as Extra Attack pays before `rules.PayError` runs, so those checks are skipped for a covered attack. If this is wanted later it belongs in `rules`, or in a feature that modifies action, bonus action, reaction and movement usage the way Extra Attack and Dash do.

Out of scope: a Dash key binding in the TUI; the Light weapon bonus-action attack (it would be a `ModifyActionUsage` feature whose `Cost()` is `CostBonusAction`, listed as its own option and chosen by sending its feature ID on `IntentAttack`; it also needs a second weapon slot); Barbarian Extra Attack (issue #43).

---

## Step 1 — `internal/domain/types/action.go`: `ActionType` zero value and text form ✅ Done

- Change the enum to start at `iota + 1`, so an unset `ActionType` is not `ActionAttack`.
- Replace `String()` with `ToString()`, matching `ActionCost`, returning the stable names: `attack`, `cast`, `use_item`, `dash`, `disengage`, `dodge`, `help`, `hide`, `ready`, `search`, `move`, `activate`. One method, one set of names.
- Add `ActionTypeFromString(s string) (ActionType, error)`, `MarshalText` and `UnmarshalText`, written the same way as `ActionCost`'s.
- Update `types_test.go`, which calls `.String()` and expects the capitalised names.

Tests pass: `ActionType` is not used outside tests yet.

## Step 2 — `internal/domain/hooks/ctx.go`: `TurnCtx` carries the budget

- Add `Budget types.TurnBudget` to `TurnCtx`. Remove `UsedAttack` and `UsedMovement`.
- `hooks.NewActivationCtx` (`constructors.go:99`) and `ResolveEndTurnIntent` (`resolve/turn.go:43`) set `Budget: actor.TurnBudget()`. `ResolveStartTurnIntent` sets it too.
- `class/recklessAttack.go:99` reads `ctx.Turn.Budget.AttacksUsed > 0` for now (Step 3 changes it).
- Update `recklessAttack_test.go`, `turn_test.go`, `feature_test.go`.

Tests pass: same information, carried as the budget.

## Step 3 — `internal/domain/types/action.go`: `ActionsUsed` becomes a slice

- `TurnBudget.ActionsUsed` becomes `[]ActionType`.
- `events.TurnBudgetSpent` gains `Action types.ActionType`, set whenever `Cost` is `CostAction`.
- `state/actor.go`: `useAction(a types.ActionType)` appends to `ActionsUsed`. `reduceTurnBudgetSpent` passes `ev.Action`.
- `rules.HasAction` compares `MaxActions(actor)` against `len(ActionsUsed)+1`.
- Resolvers that spend an action name it:
  - `resolve/utils.go` `spend` takes the `ActionType` and sets it on the `CostAction` event; attack passes `ActionAttack`, cast passes `ActionCast`.
  - `resolve/activate.go` sets `Action: types.ActionActivate` when `result.Cost == types.CostAction`.
- Reckless Attack's first-attack check becomes `slices.Contains(ctx.Turn.Budget.ActionsUsed, types.ActionAttack)`.
- Update `reduce_turn_test.go`, `rules_test.go`, `param_test.go`, `save_test.go`, `snapshot_test.go` for the slice.

`CostAttack` and `AttacksUsed` still exist after this step; Step 7 removes them.

Tests pass: the count of actions is unchanged; only its representation is.

## Step 4 — `internal/domain/types/reaction.go`: one option type

Rename `FeatureOption` to `ActionOption` and add two fields:

```go
type ActionOption struct {
	Action      ActionType
	Cost        ActionCost
	ID          FeatureInstanceID
	Name        string
	Description string
	Unavailable string
	Spell       SpellKey
	Classes     []ClassKey
}
```

- Mechanical rename across about 50 references (`controller`, `game/command.go`, `game/server.go`, `client`, `ui/tui`, tests).
- `controller.ActivationOptions` fills `Action: types.ActionActivate` and `Cost: spec.Cost`.
- `controller.ReactionOptions` fills `Cost: types.CostReaction` and leaves `Action` unset: a reaction is not an action.

Tests pass: rename plus two filled fields nobody reads yet.

## Step 5 — `internal/domain/controller/options.go`: list everything the actor can do

Rename `ActivationOptions` to `ActionOptions(turn TurnCtx) []types.ActionOption`. It returns, in this order:

1. **Move** — `Action: ActionMove`, `Cost: CostMovement`. Unavailable when `!rules.HasMovement(actor)`: `"no movement left this turn"`.
2. **Attack** — `Action: ActionAttack`, `Cost: CostAction`. `Unavailable` is `rules.PayError(actor, types.CostAction)`'s text.
3. **Cast** — one per `actor.PreparedSpellEntries()` entry whose spell's `Cost` is `CostAction` or `CostBonusAction`: `Action: ActionCast`, `Cost: spec.Cost`, `Spell`, `Classes: []types.ClassKey{entry.ClassKey}`, `Name`, `Description` from the spec. `Unavailable` is the first of the slot error, then `rules.PayError(actor, spec.Cost)`.
4. **Activate** — the existing loop.

For the slot error reuse `rules.ReactionSpellSlotError` (`rules/eligibility.go:65`), renamed `SpellSlotError`: it already accepts any slot at or above the spell's level and handles cantrips.

`PlayerController.Act` calls `ActionOptions`. `EventActions` keeps its shape; update its comment.

Add `options_test.go` cases: the four kinds are listed; an action spell is unavailable after the action is spent while a bonus action spell is not.

Tests pass: the client ignores the new entries until Step 6.

## Step 6 — `internal/client/actor.go`: the client reads options, not rules

- `ActorFrame.ActivatableFeatures` becomes `Actions []types.ActionOption`. `Client.activationOptions` becomes `actionOptions`; `applyActivationOptions` becomes `applyActionOptions`.
- Add:

```go
func (a ActorFrame) Option(action types.ActionType) (types.ActionOption, bool)
func (a ActorFrame) Options(action types.ActionType) []types.ActionOption
```

  `Option` returns the first entry with that action.
- `ui/tui/input.go`:
  - `A`: `opt, ok := caf.Option(types.ActionAttack)`; log `opt.Unavailable` when `!ok || !opt.Available()`. Remove the `rules.HasAttack` call and the `rules` import.
  - `F`: `client.FeatureItems(caf.Options(types.ActionActivate))`.
- `Client.ValidSpells` builds `SpellItem`s from `caf.Options(types.ActionCast)` that are `Available()`, reading each spec from the registry for display. Remove the `rules.CanCast` call.
- Delete `rules.CanCast` (no callers left) and the `ActorFrame` methods that only existed to satisfy `rules.Caster`, if nothing else calls them.

Tests pass: `client_test.go` updated to feed options through `EventActions`. Manual check: `A`, `C` and `F` behave as before on a fresh turn.

## Step 7 — `internal/domain/intent/intents.go`: costs come off the intents

New internal intent for an attack something else paid for:

```go
type IntentReactionAttack struct {
	AttackerID types.ActorID
	DefenderID types.ActorID
}
```

`Origin()` is `OriginInternal`. Route it to `ResolveReactionAttackIntent`, which looks up both actors, emits the attack trace event and calls `rollAttack`. `OpportunityAttack.React` returns it instead of `IntentAttack`.

The same for a cast a reaction paid for:

```go
type IntentReactionCast struct {
	CasterID  types.ActorID
	TargetIDs []types.ActorID
	SpellKey  types.SpellKey
	ClassKey  types.ClassKey
	SlotLevel int
}
```

`Origin()` is `OriginInternal`. `SpellReaction.React` returns it instead of `IntentCast`. Move the body of `ResolveCastIntent` after the cost check into a shared `castSpell(ctx, caster, spec, i intent.IntentCast)`; `ResolveReactionCastIntent` builds the `IntentCast` value from its fields and calls `castSpell` without spending anything, because `ResolveReactIntent` already spent the reaction.

Then remove `Cost` from `IntentAttack` and `IntentCast`:

- `ResolveAttackIntent`: `rules.PayError(attacker, types.CostAction)`; on success prepend `events.TurnBudgetSpent{ActorID, Cost: CostAction, Action: ActionAttack}`.
- `ResolveCastIntent`: take the cost from `spec.Cost` (unset means `CostAction`). `CostAction` and `CostBonusAction` are checked with `PayError` and spent, with `Action: ActionCast` for an action. A spell whose cost is `CostReaction` is rejected: `"<name> is cast as a reaction"`. Today a controller can send `IntentCast` for Shield with an empty cost and cast it with no trigger and no reaction spent; this closes that.
- Delete `castCost`, `spend`, the `cost` parameter of `rollAttack`, `hooks.AttackCtx.Cost` and `events.Attack.Cost`.
- Delete the guard at `game/server.go:191`.
- `Client.Attack` and the AI stop setting `Cost`. `Client.Cast` loses its `cost` parameter (`ui/tui/cast.go:51`, `ui/tui/targets.go:24`).
- Delete `types.CostAttack` with its string cases, `TurnBudget.AttacksUsed`, `Actor.useAttack`, `rules.MaxAttacks`, and the `CostAttack` cases in `rules.PayError` and `reduceTurnBudgetSpent`.
- `rules.HasAttack` becomes `HasAction` for now (Step 9 adds hooks). The AI's `!HasAction || !HasAttack` check keeps compiling.

Update `attack_test.go`, `spell_test.go`, `route_test.go`, `server_test.go`, `shield_test.go`, `helpers_test.go`, `eligibility_test.go`, `rules_test.go`. Add:

- an Opportunity Attack leaves `ActionsUsed` empty;
- a second attack fails with "no action left this turn";
- `IntentCast` for Shield is rejected and spends nothing;
- Shield through the reaction window spends exactly one reaction and one slot.

Tests pass: one attack per action, as today; an Opportunity Attack still costs only the reaction.

## Step 8 — `internal/domain/hooks/interfaces.go`: usage hooks

Delete `ModifyTurnBudget`. Add:

```go
type Usable interface {
	Feature
	Use(ctx *UseCtx)
}

type ModifyActionUsage interface {
	Usable
	ModifyActionUsage(ctx *TurnCtx, a types.ActionType) bool
	Cost() types.ActionCost
}

type ModifyMovementUsage interface {
	Usable
	ModifyMovementUsage(ctx *TurnCtx) bool
}
```

Both checks are side-effect-free. `Cost()` is what covering the action costs; `CostFree` for Extra Attack.

`reduceActivateFeature` ranges over `hooks.Of[hooks.Usable]` instead of `hooks.Of[hooks.Activatable]`.

Tests pass: `Activatable` already has `Use`, so every activatable is still found. Update `feature_test.go` where it names `ModifyTurnBudget`.

## Step 9 — `internal/domain/rules/rules.go`: covers

```go
type UsageActor interface {
	hooks.TurnActor
	TurnBudget() types.TurnBudget
	Hooks() []hooks.Feature
}

type TurnTaker interface {
	TurnActor
	UsageActor
}

func ActionCover(actor UsageActor, a types.ActionType) (hooks.ModifyActionUsage, bool)
func MovementCover(actor UsageActor) (hooks.ModifyMovementUsage, bool)
```

- Both build `hooks.TurnCtx{Actor: actor, Budget: actor.TurnBudget()}`.
- `ActionCover` returns the first `ModifyActionUsage` hook that returns true and whose `Cost()` is `CostFree`. A cover with a cost is never picked automatically.
- `MovementCover` returns the first `ModifyMovementUsage` hook that returns true.
- `HasAttack(actor TurnTaker)`: false under `ActionBlockingEffects`; otherwise a cover for `ActionAttack` exists or `HasAction(actor)`.
- `HasMovement(actor TurnTaker)`: the blocking-effect checks as today; then base movement is left or a movement cover exists.

Add `rules_test.go` cases with a fake hook for each function.

Tests pass: with no feature implementing the hooks, both functions answer as before. The client no longer calls either (Step 6).

## Step 10 — `internal/domain/resolve/attack.go`: a cover pays first

Add to `resolve/utils.go`:

```go
func useFeature(actorID types.ActorID, f hooks.Feature) events.ActivateFeature
```

It fills `TargetID`, `InstanceID`, and `Key` when `f` is a `feature.Feature`.

`ResolveAttackIntent`:

1. `rules.ActionCover(attacker, types.ActionAttack)` found: the budget event is `useFeature(attacker.ID(), cover)`.
2. Otherwise `rules.PayError(attacker, types.CostAction)`; on success the budget event is the `TurnBudgetSpent` from Step 7.
3. Otherwise return the error.

`resolve.Combatant` gains `Movement() types.DistanceFeet` so an attacker is a `rules.UsageActor`; add it to test fakes.

In `controller.ActionOptions`, the Attack entry gets `Cost: types.CostFree` and no `Unavailable` when a cover exists.

Tests pass: no feature covers attacks yet.

## Step 11 — `internal/domain/feature/class/extraAttack.go`: Extra Attack

```go
type ExtraAttack struct {
	id       types.FeatureInstanceID
	classKey types.ClassKey
	used     int
}
```

- `Type()` is `types.FeatureExtraAttack` (the key exists). `NewExtraAttack(ctx feature.Ctx) feature.Feature`; add it to the spec list in `class/register.go`.
- `ModifyActionUsage(ctx, a)`: `a == types.ActionAttack` and `f.used` is less than the number of `ActionAttack` entries in `ctx.Budget.ActionsUsed`. A count, not a bool, so a second Attack action from Action Surge gets its own extra attack.
- `Cost()` returns `types.CostFree`. `Use` does `f.used++`.
- `OnEvent`: on `events.TurnStarted` for `ctx.Owner.ID()`, set `f.used = 0`; return nil.
- `ToParams`: `id`, `class`, and `used` with `HintInt`.
- `content/classes/fighter.json`: add levels 4 (no features) and 5 (`"feature.generic.extra_attack"`), copying level 3's `SpellcastingProgression`. Mirror in `testutil/fixtures/fighter.go`.

Tests:

- `extraAttack_test.go`: the check before and after an attack, `Use`, reset on the owner's `TurnStarted` only, `used` round-trips through params.
- `resolve`: first attack spends the action, second is covered, third fails; with Action Surge active, four attacks succeed and the fifth fails.
- `game`: a level 5 Fighter attacks, moves one tile, attacks again.

## Step 12 — `internal/domain/feature/dash.go`: Dash

```go
type Dash struct {
	id   types.FeatureInstanceID
	used types.DistanceTiles
}
```

- New key `types.FeatureDash FeatureKey = "feature.generic.dash"`. Register its factory in `feature.RegisterAll`. `state/actor_factory.go` adds `feature.NewDash()` when `!a.features.HasType(types.FeatureDash)`, beside Opportunity Attack.
- `ModifyMovementUsage(ctx)`: with `speed := types.ToTiles(ctx.Actor.Movement())` and `dashes` the number of `ActionDash` entries in `ctx.Budget.ActionsUsed`, true when `ctx.Budget.MovementUsed >= speed` and `f.used < speed*dashes`. Base movement is spent first; Dash covers only what is beyond it.
- `Use` does `f.used++`. `OnEvent` resets it on the owner's `TurnStarted`. `ToParams`: `id` and `used`.

Taking the action:

```go
type IntentDash struct {
	ActorID types.ActorID
}
```

`Origin()` is `OriginController`. Route it to `ResolveDashIntent` (`resolve/dash.go`): `ctx.TurnActorLookup`, `rules.PayError(actor, types.CostAction)`, then `events.TurnBudgetSpent{ActorID, Cost: CostAction, Action: ActionDash}`. `resolve.TurnActor` gains `HasAnyEffect` and `IsDead` so `PayError` accepts it.

`ResolveMoveIntent`: look the mover up with `ctx.TurnActorLookup`. If `rules.MovementCover(actor)` is found, the budget event is `useFeature(actor.ID(), cover)`; otherwise `TurnBudgetSpent{CostMovement}` as today. No move is rejected for lack of movement.

`controller.ActionOptions` adds a Dash entry after Attack: `Action: ActionDash`, `Cost: CostAction`, `Unavailable` from `rules.PayError(actor, types.CostAction)`.

Tests:

- `dash_test.go`: false with base movement left; true after a Dash once base is spent; false after `speed` uses; two Dashes give `2*speed`; reset; params round-trip.
- `resolve`: Dash with no action fails; a move past base movement emits `ActivateFeature` for Dash and not `TurnBudgetSpent`.
- `state`: every new actor has exactly one Dash feature; a loaded actor keeps its saved one.

## Step 13 — `internal/domain/controller/ai.go`: the AI dashes to close distance

Rewrite the tail of `nextIntent`, after the target is chosen and `aPos` is known. Remove the `!rules.HasAction(actor) || !rules.HasAttack(actor)` early return.

1. Target in range (`distance <= 1`, or within the weapon's long range): return the `IntentAttack` if `rules.HasAttack(actor)`, otherwise nil.
2. Out of range and `rules.HasMovement(actor)`: return the `IntentMove` along the path, as today. This is true for base movement and for Dash-covered tiles.
3. Out of range, no movement, `rules.HasAction(actor)`: return `intent.IntentDash{ActorID: c.actorID}`.
4. Otherwise nil, which `Act` turns into `IntentEndTurn`.

Behaviour change: an AI that has no action left but has base movement now keeps walking toward its target; today it ends its turn.

Tests (`ai_test.go`):

- out of range with movement spent and the action available: emits `IntentDash`;
- after the Dash: emits `IntentMove`;
- Dash used up and still out of range: emits `IntentEndTurn`;
- arrives in range with the action available: emits `IntentAttack`;
- in range with no action: emits `IntentEndTurn`.

---

## Critical Files

| Step | File | Change |
|------|------|--------|
| 1 | `internal/domain/types/action.go` | `ActionType` from `iota + 1`, text marshalling |
| 2 | `internal/domain/hooks/ctx.go` | `TurnCtx.Budget` replaces `UsedAttack`/`UsedMovement` |
| 3 | `internal/domain/types/action.go`, `events/turn.go`, `state/reduce_turn.go`, `rules/rules.go` | `ActionsUsed []ActionType`, `TurnBudgetSpent.Action` |
| 4 | `internal/domain/types/reaction.go` | `FeatureOption` → `ActionOption` with `Action`, `Cost` |
| 5 | `internal/domain/controller/options.go` | `ActionOptions`: move, attack, cast, activate |
| 6 | `internal/client/actor.go`, `client/client.go`, `ui/tui/input.go` | client reads options; no economy rules |
| 7 | `internal/domain/intent/intents.go`, `resolve/attack.go`, `resolve/spell.go`, `feature/spell_reaction.go`, `game/server.go` | `IntentReactionAttack`, `IntentReactionCast`; `Cost` off intents; `CostAttack` deleted |
| 8 | `internal/domain/hooks/interfaces.go`, `state/reduce_feature.go` | `Usable`, `ModifyActionUsage`, `ModifyMovementUsage` |
| 9 | `internal/domain/rules/rules.go` | `ActionCover`, `MovementCover`, hook-aware `HasAttack`/`HasMovement` |
| 10 | `internal/domain/resolve/attack.go`, `resolve/utils.go` | cover pays before the action |
| 11 | `internal/domain/feature/class/extraAttack.go`, `content/classes/fighter.json` | Extra Attack, Fighter 4–5 |
| 12 | `internal/domain/feature/dash.go`, `resolve/dash.go`, `resolve/move.go`, `state/actor_factory.go` | Dash feature, `IntentDash`, covered movement |
| 13 | `internal/domain/controller/ai.go` | attack / move / dash / end turn order |

## Verification

- `make test` — all tests pass after every step.
- `make build` — compiles clean after every step.
- Manual, level 5 Fighter in combat:
  - `A` twice succeeds; a third `A` logs "no action left this turn".
  - Attack, move a tile, attack again: both attacks land in the same turn.
  - Activate Action Surge: two more attacks are available.
  - An enemy leaving reach still triggers the Opportunity Attack prompt, and taking it does not use the next turn's action.
- Manual, spells: after an action spell, action spells are gone from `C` and bonus action spells remain.
- Manual, AI: place an enemy more than its Speed away. It moves its Speed, dashes, moves again, and ends its turn when the Dash runs out; on a later turn it attacks when it arrives with its action.
- Save and load mid-turn after one attack as a level 5 Fighter: the second attack is still available and the third is not.
