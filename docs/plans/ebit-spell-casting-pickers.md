# Ebit Target, Area, and Spell Pickers

## Context

`docs/plans/ebitenui-panel-integration.md` migrated the sidebar/map/log panels
onto ebitenui's retained widget tree specifically so that "popup pickers
(spell / target / location) are coming" could be added next, but explicitly
scoped them out. That groundwork is done: `internal/ui/ebit/components` has
bordered-panel, container, and text helpers, and `mapview.go`'s `renderMap`
already has full draw passes for a tile cursor and an AoE highlight
(`RenderCtx.CursorPos` / `TilePickPending` / `HighlightedTiles`) — but nothing
populates them, and `game.go`'s `mapDraw` closure actively zeroes all three
every frame, so this plumbing is dead.

The TUI (`internal/ui/tui`) already implements the full feature this plan
ports: `A` opens a target picker (attack), `C` opens a spell picker, spells
with `Level > 0` continue to a slot-level picker, and `TargetArea` spells
continue to a tile-cursor picker (or cast immediately at the caster's tile if
`AreaSpec.CasterOrigin`). The non-UI logic behind all of this —
`client.Client.Attack` / `Cast` / `ValidTargets` / `ValidSpells` / `PlayerPos`,
`client.TargetItem` / `SpellItem`, and `domain/targeting.TargetSpec` /
`AreaSpec` — is UI-agnostic and already used identically by both UIs. Only
the TUI's rendering (`bubbles/list.Model` + `PlaceOverlayCentered`) and input
dispatch (`Model.Update`'s priority chain) are TUI-specific and need an ebit
equivalent.

**Each picker owns itself.** `client.Frame` already carries `TargetingPending`
and `SpellSelectPending` fields that the TUI mutates directly as local UI
state (they're never set by the server) — ebit reuses those same fields the
same way, plus two new ebit-local flags (`slotPickPending`, `tilePickPending`)
mirroring `tui.Model`'s own fields. `handleInput` dispatches on these flags
exactly like `tui.Model.Update` does (model.go:102-127). There is no generic
"Game has an active popup" concept: each picker holds its own
`*widget.Window` field and is responsible for opening and closing it.

The one piece of genuinely shared, *stateless* code is the popup shell
itself — a header line plus arbitrary content (a list today, a plain text
dialog later), wrapped in the existing panel chrome and centered via
ebitenui's `widget.Window`. That's a plain constructor function, not a
Game method, and it doesn't know or care which picker is calling it.

ebitenui ships its own selectable list (`widget.List`, event-driven via
`EntrySelectedEvent`) and modal container (`widget.Window`, added via
`ui.AddWindow` / closed via `win.Close()`), confirmed against
`github.com/ebitenui/ebitenui@v0.7.3`'s `widget/list.go`, `widget/window.go`,
and `_examples/widget_demos/window/main.go`. `widget.List`'s default key
handling moves focus with Up/Down, and each entry renders as a `widget.Button`,
which already fires its click handler on Enter/Space when focused
(`widget/button.go:838`). So a picker gets full mouse *and* keyboard
navigation for free — ebit only needs to handle cancel (Escape/Q) and, for
the tile picker, cursor movement.

`widget.List` itself is not wrapped in `components`: this codebase has no
generics anywhere, and each picker needs a different entry type (`TargetItem`,
`SpellItem`, `int`), so each builds its own `widget.List` directly at its
call site.

File layout mirrors the TUI package directly: `targets.go` for the
attack/target picker, `cast.go` for the spell/slot/tile picker, matching
`tui/targets.go` and `tui/cast.go` by name and scope.

Scope: attack-target picker, spell picker (+ its slot-level follow-up), and
the area/tile-cursor picker. Reactions, features, inventory, and prompt
pickers are out of scope — not requested, and portable the same way later.

---

## ~~Step 1 — `internal/ui/ebit/components/popup.go`: popup window helpers~~ ✓ Done

### `NewPopup`

```go
func NewPopup(contents widget.Containerer, screenW, screenH int) *widget.Window
```

Builds `widget.NewWindow(widget.WindowOpts.Contents(contents), widget.WindowOpts.Modal(), widget.WindowOpts.CloseMode(widget.NONE))`,
reads `contents.PreferredSize()`, and centers it:

```go
w, h := contents.PreferredSize()
r := image.Rect(0, 0, w, h).Add(image.Pt((screenW-w)/2, (screenH-h)/2))
win.SetLocation(r)
```

Same centering pattern as the upstream example
(`_examples/widget_demos/window/main.go:113-121`). No title bar — this
codebase's panels are chrome-drawn via nine-slice, not window title bars.
Caller owns `ui.AddWindow(win)` and later `win.Close()`.

### `NewHeaderedPopup`

```go
func NewHeaderedPopup(ns *euimage.NineSlice, face *text.GoTextFace, clr color.Color, header string, content widget.PreferredSizeLocateableWidget, screenW, screenH int) *widget.Window
```

Builds `NewVerticalContainer()` holding a `NewText(face, clr)` header row
followed by `content`, wraps that in `NewPanel(ns, widget.NewAnchorLayout())`
(same chrome the sidebar/log/map panels use), and returns
`NewPopup(panel, screenW, screenH)`.

Takes only the primitive values it needs (nine-slice, font face, color,
target size) rather than `ebit`'s `RenderCtx` — nothing here is `ebit`-specific,
so this stays in `components` next to `NewPopup` instead of needing a second
`ebit`-package file. Callers (Steps 3-4) already hold `g.rctx` and pass its
fields through: `components.NewHeaderedPopup(g.rctx.panelNS, g.rctx.face, colorWhite, header, list, int(ScreenWidth*g.rctx.scale), int(ScreenHeight*g.rctx.scale))`.

`content` is deliberately typed as the interface `widget.PreferredSizeLocateableWidget`
rather than `*widget.List` — this plan only ever passes a list, but nothing
here is list-specific, so a future non-list popup (e.g. a plain text confirm
dialog) reuses it unchanged.

Tests pass: new file, no existing callers.

---

## ~~Step 2 — `internal/ui/ebit/game.go`: picker flow-state on `Game`~~ ✓ Done

`Game` (game.go:19) gets one field per picker window, plus the flow-state
that threads a spell selection through slot → target/tile pick — mirroring
`tui.Model`'s own fields (model.go:33-40), which are UI-local for the same
reason:

```go
type Game struct {
    // ... existing fields ...
    selectedSpell     *client.SpellItem
    selectedSlotLevel int
    selectedTargets   []types.ActorID
    targetPicksLeft   int
    slotPickPending   bool
    tilePickPending   bool
    cursorPos         types.Pos
    targetWindow      *widget.Window
    spellWindow       *widget.Window
    slotWindow        *widget.Window
}
```

No generic "active popup" field — each window field is opened and closed
only by its own picker's code (Steps 3-4).

`mapDraw`'s closure (game.go:92-103) currently zeroes the highlight fields:

```go
g.rctx.TilePickPending = false
g.rctx.CursorPos = types.Pos{}
g.rctx.HighlightedTiles = nil
```

Replace with real population, mirroring `tui.Model.View()` (model.go:178-189):

```go
g.rctx.TilePickPending = g.tilePickPending
g.rctx.CursorPos = g.cursorPos
g.rctx.HighlightedTiles = nil
if g.tilePickPending && g.selectedSpell != nil && g.rctx.frame.Map.World != nil {
    if playerPos, ok := g.cl.PlayerPos(); ok {
        tiles, _ := g.rctx.frame.Map.World.TilesInArea(playerPos, g.cursorPos, g.selectedSpell.Spec.TargetingSpec.AreaSpec)
        g.rctx.HighlightedTiles = make(map[types.Pos]bool, len(tiles))
        for _, t := range tiles {
            g.rctx.HighlightedTiles[t] = true
        }
    }
}
```

This makes `mapview.go`'s existing AoE-highlight and cursor draw passes
(mapview.go:64-95) live for the first time. `mapview.go` itself is unchanged.

Tests pass: additive fields; behavior is unchanged while `tilePickPending`
stays false (its zero value), matching current output until Step 5 sets it.

---

## ~~Step 3 — `internal/ui/ebit/targets.go`: attack/target picker~~ ✓ Done

Mirrors `tui/targets.go` by name and scope. Methods on `*Game`.

### `openAttackPicker`

Mirrors `tui/input.go`'s `"A"` case (input.go:49-58):

```go
caf := g.cl.CurrentActorFrame()
if !rules.HasAttack(caf) {
    // emit error via g.sink, return
}
targets := g.cl.ValidTargets(caf.Weapon.TargetSpec)
if len(targets) == 0 {
    // emit error via g.sink, return
}
g.openTargetPicker(targets, "Select a target:")
```

### `openTargetPicker`

```go
func (g *Game) openTargetPicker(targets []client.TargetItem, header string)
```

Builds the list directly (no shared list helper — see Context), registers
the selection handler, builds the popup via `components.NewHeaderedPopup`
(Step 1), stores it on `g.targetWindow`, and adds it to the UI:

```go
var f text.Face = g.rctx.face
entries := make([]any, len(targets))
for i, t := range targets {
    entries[i] = t
}
list := widget.NewList(
    widget.ListOpts.Entries(entries),
    widget.ListOpts.EntryFontFace(&f),
    widget.ListOpts.EntryLabelFunc(func(e any) string {
        t := e.(client.TargetItem)
        return fmt.Sprintf("%s (%d ft.)", t.Name, t.Distance.Feet())
    }),
    widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) {
        g.onTargetSelected(args.Entry.(client.TargetItem))
    }),
)
g.targetWindow = components.NewHeaderedPopup(g.rctx.panelNS, g.rctx.face, colorWhite, header, list,
    int(ScreenWidth*g.rctx.scale), int(ScreenHeight*g.rctx.scale))
g.ui.AddWindow(g.targetWindow)
```

### `onTargetSelected`

Ports `tui/targets.go:handleTargetingInput`'s enter-case (targets.go:16-40).
Closes its own window — no shared close helper:

```go
if g.selectedSpell != nil {
    g.selectedTargets = append(g.selectedTargets, t.ID)
    g.targetPicksLeft--
    if g.targetPicksLeft > 0 {
        return // same window stays open for the next pick
    }
    g.cl.Cast(g.selectedTargets, types.Pos{}, sel.Key, g.selectedSlotLevel, sel.Spec.Cost, sel.ClassKey)
    g.selectedSpell = nil
    g.selectedTargets = nil
} else {
    g.cl.Attack(t.ID)
}
g.targetWindow.Close()
g.targetWindow = nil
g.rctx.frame.TargetingPending = false
```

Errors go through `g.sink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: err.Error()})`,
matching `handleInput`'s existing error style (input.go:58).

### `handleTargetingInput`

The only manual input this picker needs — everything else is ebitenui's own
List/Button key handling, already running via `g.ui.Update()` before
`handleInput` is called:

```go
func (g *Game) handleTargetingInput() error {
    if inpututil.IsKeyJustPressed(eb.KeyEscape) || inpututil.IsKeyJustPressed(eb.KeyQ) {
        g.targetWindow.Close()
        g.targetWindow = nil
        g.rctx.frame.TargetingPending = false
        g.selectedSpell = nil
        g.selectedTargets = nil
        g.targetPicksLeft = 0
    }
    return nil
}
```

New imports needed: `fmt`, `github.com/dbd/ShellQuest/internal/domain/rules`,
`github.com/dbd/ShellQuest/internal/trace`,
`github.com/hajimehoshi/ebiten/v2/text/v2`.

Tests pass: new file; nothing calls these methods until Step 5 wires the
trigger key and dispatch, so `make build-internal` stays green with them
unreferenced (Go allows unused methods, unlike unused locals).

---

## ~~Step 4 — `internal/ui/ebit/cast.go`: spell, slot, and area/tile picker~~ ✓ Done

Mirrors `tui/cast.go` by name and scope. Methods on `*Game`.

### `openSpellPicker` / `onSpellSelected` / `handleSpellSelectInput`

Mirrors `"C"` case and `handleSpellSelectInput` (input.go:59-66, cast.go:16-27).
Same construction as `openTargetPicker` (Step 3), but entries are
`[]client.SpellItem`, label is `s.Title()`, header is `"Select a spell:"`,
stored on `g.spellWindow`, and the selected handler calls
`g.onSpellSelected(args.Entry.(client.SpellItem))`:

```go
func (g *Game) onSpellSelected(s client.SpellItem) {
    g.selectedSpell = &s
    g.spellWindow.Close()
    g.spellWindow = nil
    g.rctx.frame.SpellSelectPending = false
    if s.Spec.Level == 0 {
        g.proceedAfterSlotPick(0)
    } else {
        g.openSlotPicker()
    }
}

func (g *Game) handleSpellSelectInput() error {
    if inpututil.IsKeyJustPressed(eb.KeyEscape) || inpututil.IsKeyJustPressed(eb.KeyQ) {
        g.spellWindow.Close()
        g.spellWindow = nil
        g.rctx.frame.SpellSelectPending = false
    }
    return nil
}
```

### `openSlotPicker` / `handleSlotPickInput`

TUI's slot picker is a raw digit-key menu; ebit has no raw-digit input path,
so this is a `widget.List` too — entries `[]int`, built from
`g.rctx.frame.CurrentActorFrame.SpellSlots`, keeping levels
`>= g.selectedSpell.Spec.Level` where `slots[lvl] > 0`. Label:
`fmt.Sprintf("Level %d (%d remaining)", lvl, slots[lvl])`. Header:
`"Cast at slot level:"`. Stored on `g.slotWindow`. Selected handler:

```go
func (g *Game) onSlotSelected(level int) {
    g.slotWindow.Close()
    g.slotWindow = nil
    g.slotPickPending = false
    g.proceedAfterSlotPick(level)
}

func (g *Game) handleSlotPickInput() error {
    if inpututil.IsKeyJustPressed(eb.KeyEscape) || inpututil.IsKeyJustPressed(eb.KeyQ) {
        g.slotWindow.Close()
        g.slotWindow = nil
        g.slotPickPending = false
        g.selectedSpell = nil
    }
    return nil
}
```

`openSlotPicker` sets `g.slotPickPending = true` after building and adding
the window, so `handleInput`'s dispatch (Step 5) routes to
`handleSlotPickInput`.

### `proceedAfterSlotPick`

Direct port of `cast.go:86-120`:

```
g.selectedSlotLevel = level
sel := g.selectedSpell
if sel.Spec.TargetingSpec.Mode == targeting.TargetArea:
    if sel.Spec.TargetingSpec.AreaSpec.CasterOrigin:
        pos, _ := g.cl.PlayerPos()
        g.cl.Cast(nil, pos, sel.Key, level, sel.Spec.Cost, sel.ClassKey)
        g.selectedSpell = nil
    else:
        pos, _ := g.cl.PlayerPos()
        g.cursorPos = pos
        g.tilePickPending = true
    return
targets := g.cl.ValidTargets(sel.Spec.TargetingSpec)
if len(targets) == 0: emit error, clear selectedSpell, return
picksNeeded := sel.Spec.Scaling.TargetPerLevel[level]
if picksNeeded == 0: picksNeeded = 1
g.targetPicksLeft = picksNeeded
g.rctx.frame.TargetingPending = true
g.openTargetPicker(targets, fmt.Sprintf("Select a target (%d remaining):", picksNeeded))
```

### `handleTilePickInput` / `moveCursor`

Ports `tui/cast.go:handleTilePickInput` (cast.go:39-63) and
`tui/model.go:moveCursor` (model.go:132-147):

```go
func (g *Game) handleTilePickInput() error
func (g *Game) moveCursor(newPos types.Pos)
```

`handleTilePickInput`: Escape/Q clears `g.selectedSpell` and
`g.tilePickPending`. WASD/arrow keys (`inpututil.IsKeyJustPressed`, one tile
per press, no chording — matching the TUI's unchorded cursor move) call
`g.moveCursor` with the candidate position. Enter calls
`g.cl.Cast(nil, g.cursorPos, sel.Key, g.selectedSlotLevel, sel.Spec.Cost, sel.ClassKey)`,
then clears `selectedSpell`/`tilePickPending`. No window involved — this
picker is the map cursor, not a popup.

`moveCursor` bounds-checks against `g.rctx.frame.Map.{Width,Height}` and, if
`g.selectedSpell.Spec.TargetingSpec.RangeNormal > 0`, range-clamps via
`g.rctx.frame.Map.World.Distance(playerPos, newPos)` — identical to
`tui.Model.moveCursor`.

New imports needed: `fmt`, `github.com/dbd/ShellQuest/internal/domain/targeting`,
`github.com/dbd/ShellQuest/internal/trace`.

Tests pass: new file; nothing calls these methods until Step 5.

---

## ~~Step 5 — `internal/ui/ebit/input.go`: dispatch pickers ahead of movement~~ ✓ Done

Restructure `handleInput` (input.go:12-62) into a flat priority chain, the
same shape as `tui.Model.Update` (model.go:102-127):

```go
func (g *Game) handleInput(frame client.Frame) error {
    if g.tilePickPending {
        return g.handleTilePickInput()
    }
    if g.slotPickPending {
        return g.handleSlotPickInput()
    }
    if g.rctx.frame.TargetingPending {
        return g.handleTargetingInput()
    }
    if g.rctx.frame.SpellSelectPending {
        return g.handleSpellSelectInput()
    }
    if inpututil.IsKeyJustPressed(eb.KeyEscape) || inpututil.IsKeyJustPressed(eb.KeyQ) {
        return eb.Termination
    }
    if !frame.NeedsInput {
        g.pendingMove = false
        return nil
    }

    shift := eb.IsKeyPressed(eb.KeyShiftLeft) || eb.IsKeyPressed(eb.KeyShiftRight)
    if shift && inpututil.IsKeyJustPressed(eb.KeyA) {
        g.openAttackPicker()
        g.rctx.frame.TargetingPending = true
        return nil
    }
    if shift && inpututil.IsKeyJustPressed(eb.KeyC) {
        g.openSpellPicker()
        g.rctx.frame.SpellSelectPending = true
        return nil
    }

    // ...existing movement/end-turn body, unchanged...
}
```

(`openAttackPicker`/`openSpellPicker` only build and show the window; setting
the pending flag stays at the call site here, matching how `proceedAfterSlotPick`
sets `TargetingPending`/`slotPickPending` itself in Step 5 — the flag is what
`handleInput` checks, so whichever code transitions into a picker state is
responsible for setting it.)

Dispatch reads/writes `g.rctx.frame.TargetingPending` / `SpellSelectPending`
directly (not the `frame` parameter, which is a snapshot copy) so the flags
persist across frames the same way `tui.Model`'s do.

Quit (`Escape`/`Q`) now only terminates the game when no picker is pending —
matches the TUI's layering, where the same keys mean "quit" at the top level
but "cancel" once a picker's own handler is checked first (model.go:102-127).

`Shift+A`/`Shift+C` instead of bare `A`/`C`: `KeyA` is already move-left in
ebit's WASD scheme (input.go:28-30), and ebiten keys are physical-key
identity, not shift-aware strings like bubbletea's `msg.String()` — so the
TUI's `"a"` (move) vs `"A"` (attack) split is reproduced here via an explicit
shift check instead of relying on distinct key codes.

Tests pass: `make build-internal` compiles; existing movement/end-turn/quit
behavior is unchanged, since the new branches only fire on `Shift+A`/`Shift+C`
or when a picker is already pending (all false by default).

---

## Critical Files

| Step | File | Change |
|------|------|--------|
| 1 | `internal/ui/ebit/components/popup.go` | new: `NewPopup` (raw `widget.Window`, centered) + `NewHeaderedPopup` (header+content+panel chrome) |
| 2 | `internal/ui/ebit/game.go` | per-picker window fields + flow-state on `Game`; make `mapDraw`'s cursor/highlight data real |
| 3 | `internal/ui/ebit/targets.go` | new: attack trigger, target picker, owns `targetWindow` |
| 4 | `internal/ui/ebit/cast.go` | new: spell/slot/tile picker, owns `spellWindow`/`slotWindow` |
| 5 | `internal/ui/ebit/input.go` | flat dispatch chain; `Shift+A`/`Shift+C` triggers |

---

## Verification

```
make build-internal
make test
```

Then manually test (`make builde && ./espsq`, save with an attack-capable
weapon, one leveled spell, and one cantrip prepared):

1. `Shift+A` with an enemy in range opens the target popup; arrows move the
   highlight, Enter attacks, Escape cancels with no intent sent.
2. `Shift+C` opens the spell popup; a cantrip skips straight to its
   target/tile flow, a leveled spell opens the slot popup first.
3. A multi-target spell (`Scaling.TargetPerLevel > 1`) keeps the target
   popup open across multiple picks, casting only once `targetPicksLeft`
   reaches 0.
4. A `TargetArea` spell without `CasterOrigin` opens the tile-cursor picker:
   WASD/arrows move the cursor (clamped to `RangeNormal` and map bounds),
   the AoE highlight and cursor tile render, Enter casts, Escape cancels.
5. A `CasterOrigin` area spell casts immediately at the player's tile, no
   picker shown.
6. Quit (`Escape`/`Q`) with no picker open still exits the game as before.
