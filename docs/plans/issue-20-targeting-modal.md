# Issue 20: Targeting Modal for Player Attack Selection

## Context

Player attack hardcodes `ActorID(2)` as the defender. This plan adds a list-style targeting
modal (like the reactions picker) that shows valid enemies in range when the player presses A.
Pressing Enter confirms and sends `IntentAttack`; Escape cancels.

As a prerequisite, the snapshot is refactored to replace `WeaponName`/`ArmorName` strings with
full value structs (`WeaponSnapshot`, `ArmorSnapshot`). This gives the server the data it needs
to compute range-filtered targets, and the TUI richer display data going forward.

---

## ~~Step 1 — Inventory snapshot refactor~~ ✓ Done

`WeaponSnapshot` and `ArmorSnapshot` are defined in `internal/game/snapshot.go` and
mirrored on `ActorFrame` in `internal/client/client.go`. Sidebar uses `a.Weapon.Name` /
`a.Armor.Name` directly. No `Has*` bools — empty `Name` is the sentinel.

Actual implemented fields (trimmed to only what the client needs):

```go
type WeaponSnapshot struct {
    Name        string
    RangeNormal types.DistanceFeet
    RangeFar    types.DistanceFeet  // note: RangeFar, not RangeLong
    DamageDice  dice.Dice
    BaseDamage  int
    ToHit       int
}

type ArmorSnapshot struct {
    Name string
    AC   int
}
```

---

## Step 2 — AttackTargets in snapshot

**File: `internal/game/snapshot.go`**

Add:
```go
type AttackTarget struct {
    ID         types.ActorID
    Name       string
    DistanceFt int
}
```

Add `AttackTargets []AttackTarget` to `Snapshot`.

**File: `internal/game/server.go`**

In `Server.snapshot()`, after calling `s.game.Snapshot()`, compute attack targets if
the current turn actor is player-controlled:

```
currentActorID = snap.Combat.Current (or snap.Exploration.Current based on mode)
if _, isPlayer := s.playerInputs[currentActorID]; isPlayer {
    attacker = s.game.state.Actors[currentActorID]
    if rules.HasAction(attacker) && rules.HasAttack(attacker) {
        for each other actor in s.game.state.Actors:
            skip if dead
            skip if !targeting.FilterEnemies.Allows(rules.RelationBetween(attacker, candidate))
            dist = s.game.state.World.Distance(attackerPos, candidatePos)
            check range: dist <= 1 (melee) OR dist <= wpn.RangeNormal.Tiles() if ranged
            if in range: append AttackTarget{ID, Name, DistanceFt: dist.Feet()}
    }
}
```

Range logic mirrors `internal/domain/controller/ai.go:97-112`.

**File: `internal/client/client.go`**

Add `AttackTargets []game.AttackTarget` to `Frame`.
In `applySnapshot()` copy `snap.AttackTargets` into `c.frame.AttackTargets`.

---

## Step 3 — TUI targeting modal

**New file: `internal/ui/tui/targeting.go`**

Implement `renderTargetingModal(rctx *RenderCtx, w, h int) string` following `reactions.go`
pattern. The `RenderCtx` needs a `targetsList *list.Model` field added (alongside existing
`reactionsList`).

List items are `client.AttackTarget` values implementing `list.Item`:
- `Title()` → actor name
- `Description()` → distance string, e.g. `"5 ft"`

**File: `internal/ui/tui/model.go`**

1. Add `targeting bool` to `Model`.
2. In `Update()`, add targeting input gate **before** normal key handling (same pattern as
   `ReactionPending`):
   - If `m.targeting`:
     - Arrow keys / j/k: delegate to `m.rctx.targetsList`
     - Enter: call `m.cl.Attack(selectedID)`, set `m.targeting = false`
     - Escape / q: set `m.targeting = false`
     - Return early (suppress normal game keys)
   - On "A" key (currently hardcoded attack):
     - If `len(m.frame.AttackTargets) == 0`: append a log event "no targets in range", return
     - Else: populate `m.rctx.targetsList` items from `m.frame.AttackTargets`, set
       `m.targeting = true`
3. In `View()`, add:
   ```go
   if m.targeting {
       modal := renderTargetingModal(m.rctx, w/3, h/2)
       body = PlaceOverlayCentered(m.width/2, m.height/2, modal, body)
   }
   ```

**File: `internal/ui/tui/render.go`**

Add `targetsList *list.Model` to `RenderCtx`. Initialize it in the same place
`reactionsList` is initialized.

---

## Critical files

| File | Change |
|------|--------|
| `internal/game/snapshot.go` | `WeaponSnapshot`, `ArmorSnapshot`, `AttackTarget`; update `ActorSnapshot`, `Snapshot`, `Game.Snapshot()` |
| `internal/game/server.go` | compute `AttackTargets` in `Server.snapshot()` |
| `internal/client/client.go` | update `ActorFrame`, `Frame`; update `applySnapshot()` |
| `internal/client/client_test.go` | update fixture |
| `internal/ui/tui/model.go` | add `targeting` flag, targeting key handling, View overlay |
| `internal/ui/tui/render.go` | add `targetsList` to `RenderCtx` |
| `internal/ui/tui/targeting.go` | new — modal renderer |
| `internal/ui/tui/sidebar.go` | use `a.Weapon.Name` / `a.Armor.Name` |

---

## Verification

1. `make test` — all existing tests pass
2. `make build` — compiles clean
3. Manual smoke test:
   - Start game, enter combat
   - Press A → targeting list appears with enemy names and distances
   - Arrow keys cycle through targets
   - Enter confirms → attack resolves, log shows hit/miss
   - Press A again, then Escape → modal closes, no attack sent
   - If player has no remaining actions, A should show empty list or no modal (server returns empty `AttackTargets` when `HasAction == false`)
