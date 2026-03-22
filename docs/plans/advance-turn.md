# Plan: Fix AdvanceTurn — Explicit End-Turn Intent

## Context

`runCombatTurn` and `runExplorationTurn` each read a single intent, route it, and immediately call `AdvanceTurn()`. This means every action (move, attack) ends the turn instantly. The correct behavior is multi-intent turns: a player or AI submits multiple intents per turn (move, attack) and signals end-of-turn explicitly.

Additionally, `AdvanceTurn()` directly creates and applies domain events (`TurnEnded`, `TickEffects`, `TurnStarted`) bypassing the pipeline. Per the architecture rule: the `game` package must never create its own domain events.

---

## Already Completed

- `internal/domain/resolve/turn.go` — `ResolveEndTurnIntent` returns `[TurnEnded, TickEffects]`
- `internal/game/route.go` — `IntentEndTurn` case wired to `ResolveEndTurnIntent`
- `internal/game/turn.go` — `TurnEnded`/`TickEffects` removed from `AdvanceTurn`; only advances index and applies `TurnStarted`
- `internal/game/server.go` — `runCombatTurn` and `runExplorationTurn` loop on intents; detect `events.TypeTurnEnded` to break; send snapshot after each intent; log route errors via `NewRouteError`; exploration also checks `TypeAttack` to engage combat
- `internal/controller/ai.go` — returns `nil` (→ `IntentEndTurn`) early when `!rules.HasAction || !rules.HasAttack`
- `internal/domain/events/` — type constants added (`TypeTurnEnded`, `TypeTurnStarted`, `TypeAttack`, etc.) for safe string comparison
- `internal/domain/rules/rules.go` — `HasAction` and `HasAttack` added; check `MaxActions`/`MaxAttacks` vs `TurnBudget.ActionsUsed`/`AttacksUsed`
- `internal/domain/types/interfaces.go` — `TurnBudget() TurnBudget` added to `Combatant`
- `internal/trace/trace.go` — `ErrorEvent(name, err)` helper added
- `internal/game/events.go` — `RouteError` typed trace event and `NewRouteError` constructor added
- `internal/client/client.go` — `Frame.Log` changed to `[]trace.Event`; `applySnapshot` appends `snap.LogEvents` directly
- `internal/ui/tui/model.go` — error logging uses `trace.ErrorEvent()`

---

## Remaining Work

### 1. AI movement — `internal/controller/ai.go`

The AI returns `nil` (treated as `IntentEndTurn`) when out of attack range. It should instead move one step toward the target, enabling OA testing.

Add `stepToward(from, to types.Pos) types.Pos` — clamp delta to [-1, 0, 1] on each axis. Pure function, no world state needed. Check movement budget with `rules.HasMovement` (or `budget.MovementUsed == 0` directly).

```go
// after the action-spent check:
distance := turn.State.World.Distance(aPos, tPos)

if distance <= 1 || withinWeaponRange(actor, distance) {
    return attackIntent(...), nil
}

// move toward target if movement available
if budget.MovementUsed == 0 {
    return intent.IntentMove{TargetActorID: c.actorID, TargetPos: stepToward(aPos, tPos)}, nil
}

return nil, nil // -> IntentEndTurn
```

### 2. Reaction key handling — `internal/ui/tui/model.go`

`Update()` has no key handling for the reaction modal. When `m.frame.ReactionPending`, key presses must accept or decline. The server blocks on `<-s.intents` in `collectReactions` waiting for the player's intent.

Accept: call `m.cl.React(m.frame.ReactionOptions[0].FeatureInstanceID)` on `"y"`.

Decline: requires a pass/skip mechanism. Add `IntentPass` to the domain and `Pass()` to the client. In the `collectReactions` player branch, if the received intent is `IntentPass`, set `ri = nil` so the `if ri == nil { continue }` guard skips reaction resolution.

```go
// model.go Update(), inside tea.KeyMsg, when m.frame.ReactionPending:
case "y":
    if len(m.frame.ReactionOptions) > 0 {
        _ = m.cl.React(m.frame.ReactionOptions[0].FeatureInstanceID)
    }
case "n":
    _ = m.cl.Pass()
```

---

## Files to Modify

1. `internal/controller/ai.go` — add `stepToward`; move toward target when out of range and has movement
2. `internal/domain/intent/intents.go` — add `IntentPass`
3. `internal/client/client.go` — add `Pass()` method
4. `internal/game/server.go` — handle `IntentPass` in `collectReactions` player branch
5. `internal/ui/tui/model.go` — reaction key handling in `Update()` when `m.frame.ReactionPending`

---

## Verification

- `make build` — no compilation errors
- `make test` — existing tests pass
- Manual combat: player can move then attack before ending turn with `.`; AI moves toward player across multiple intents; AI attacks when adjacent; turn advances only after explicit end-turn
- Manual OA: NPC moves away from adjacent player → player prompted; `y` fires OA; `n` skips
