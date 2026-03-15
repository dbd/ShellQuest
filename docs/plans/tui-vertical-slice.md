# Plan: Vertical Slice — Bubble Tea TUI

## Context
The game loop, server, and domain are wired but the UI is a stub. This plan introduces a `client` layer between the game server and the UI, then builds a bubbletea UI on top of it.

**Layer responsibilities:**
- **Game server**: authoritative state, intent resolution, emits `game.ServerEvent`
- **Client** (`internal/client`): translates `game.ServerEvent` → `client.Frame`; translates UI `Action`s → `game.Command`s. Knows which actors are locally player-controlled. Networking seam lives here.
- **UI** (`internal/ui`): renders `client.Frame`, emits `client.Action`s. Zero game or domain knowledge. Swappable for ebitengine or any other renderer.

**Multiple player-controlled actors from the start.** A single human may control a party of actors, each taking their turn through initiative. The client holds the full set of player-controlled actor IDs. `Frame` exposes all actors uniformly — the client annotates which are player-controlled and whose turn it is. `Send(action)` routes to whichever player-controlled actor is currently acting; the UI never deals with actor IDs.

```
[game.Server] --ServerEvent--> [client.Client] --Frame--> [ui.Model]
[ui.Model]    --Action-->      [client.Client] --Command-> [game.Server]
```

---

## Layout

```
┌─ Sidebar (25%) ─┬──── Map (50%) ────┬─ Log (25%) ─┐
│ Bobert [P]       │  . . . . . . .   │ [Combat]     │
│ HP: 20/30        │  . @ . . . . .   │ AttackRoll   │
│ Weapon: —        │  . . . . E . .   │ DamageApply  │
│ Armor:  —        │  . . . . . . .   │ Gorwin turn  │
│                  │                  │              │
│ Gorwin  30/30    │  f=attack        │              │
│                  │  .=wait  q=quit  │              │
└──────────────────┴──────────────────┴──────────────┘
* = current turn
```

---

## Phase 1 — Extend Snapshot

**Files:** `internal/game/snapshot.go`, `internal/game/game.go`

### `internal/game/snapshot.go`

```go
type ActorSnapshot struct {
    ID         types.ActorID
    Name       string
    HP         int
    MaxHP      int
    Dead       bool
    WeaponName string // empty if none equipped
    ArmorName  string // empty if none equipped
}

// WorldSnapshot carries the spatial state of the world.
// ActorPos is the authoritative position relation for this area.
// In future this will also carry the generation method and seed for PCG.
type WorldSnapshot struct {
    Width    int
    Height   int
    ActorPos map[types.ActorID]types.Pos
}

type CombatSnapshot struct {
    Order        []types.ActorID
    Current      types.ActorID
    Round        int
    PlayerTarget types.ActorID // game-resolved default attack target
}

type Snapshot struct {
    Actors      map[types.ActorID]ActorSnapshot
    World       WorldSnapshot
    Logs        []trace.Event // structured trace events from this turn's resolve/reduce.
                              // trace.EventRaw is debug-only and must not appear here;
                              // structured events are defined in their respective caller packages.
    Mode        Mode
    Combat      CombatSnapshot
    Exploration ExplorationSnapshot
}

func (g *Game) Snapshot() Snapshot {
    as := make(map[types.ActorID]ActorSnapshot)
    for _, a := range g.state.Actors {
        snap := ActorSnapshot{
            ID:    a.ID(),
            Name:  a.Name(),
            HP:    a.HP(),
            MaxHP: a.MaxHP(),
            Dead:  a.IsDead(),
        }
        if w := a.EquippedWeapon(); w != nil {
            snap.WeaponName = w.Name()
        }
        if ar := a.EquippedArmor(); ar != nil {
            snap.ArmorName = ar.Name()
        }
        as[a.ID()] = snap
    }

    actorPos := make(map[types.ActorID]types.Pos, len(g.state.World.ActorPos))
    for id, pos := range g.state.World.ActorPos {
        actorPos[id] = pos
    }

    logs := make([]trace.Event, len(g.capture.Events))
    copy(logs, g.capture.Events)
    g.capture.Reset()

    s := Snapshot{
        Actors: as,
        World:  WorldSnapshot{Width: g.state.World.Width, Height: g.state.World.Height, ActorPos: actorPos},
        Logs:   logs,
    }

    switch g.mode {
    case CombatMode:
        var target types.ActorID
        for _, id := range g.combat.order {
            if id != g.combat.order[g.combat.index] {
                if a := g.state.Actors[id]; a != nil && !a.IsDead() {
                    target = id
                    break
                }
            }
        }
        s.Combat = CombatSnapshot{
            Order:        g.combat.order,
            Current:      g.combat.order[g.combat.index],
            Round:        g.combat.round,
            PlayerTarget: target,
        }
    case ExplorationMode:
        s.Exploration = ExplorationSnapshot{
            Order:   g.exploration.order,
            Current: g.exploration.order[g.exploration.index],
        }
    }
    return s
}
```

### `internal/game/game.go`

```go
type Game struct {
    // ... existing fields ...
    sink    trace.Sink
    capture *trace.CaptureSink
}

func NewGame(cfg Config, s *state.State) *Game {
    capture := trace.NewCaptureSink()
    sink := trace.NewMultiSink(cfg.Sink, capture)
    return &Game{
        // ... existing fields ...
        sink:    sink,
        capture: capture,
    }
}
```

---

## Phase 2 — `internal/client/` Package

### `internal/client/client.go`

```go
package client

import (
    "github.com/dbd/ShellQuest/internal/domain/intent"
    "github.com/dbd/ShellQuest/internal/domain/types"
    "github.com/dbd/ShellQuest/internal/game"
)

// ActorFrame is the UI's view of a single actor.
type ActorFrame struct {
    Name               string
    HP, MaxHP          int
    Dead               bool
    IsPlayerControlled bool // controlled by the player (vs AI)
    WeaponName         string
    ArmorName          string
}

// MapFrame is the UI's view of the world grid.
// Glyphs is a [height][width] grid, ready to render row by row.
type MapFrame struct {
    Width, Height int
    Glyphs        [][]rune // '@' local player, 'P' remote player, 'E' other, 'x' dead, '.' empty
}

// LogEntry is a single rendered line for the log panel.
type LogEntry struct {
    Scope string
    Kind  string
}

// Frame is everything the UI needs to render one tick.
// Actors preserves combat initiative order (or exploration order).
type Frame struct {
    Actors     []ActorFrame
    Map        MapFrame
    Log        []LogEntry // accumulated across turns, capped
    NeedsInput bool       // true when it is a local player's turn
    Round      int
    Mode       string // "combat" | "exploration"
}

// Client translates between the game server and the UI.
// playerIDs is the set of locally controlled actors — multiple from the start.
// For networking: replace the channel pair with a network connection.
type Client struct {
    playerIDs map[types.ActorID]struct{}
    cmds      chan<- game.Command
    evts      <-chan game.ServerEvent

    currentActor types.ActorID // whose turn it is, updated each snapshot
    targetID     types.ActorID // game-resolved attack target, updated each snapshot
    frame        Frame
    logCap       int
}

func New(playerIDs []types.ActorID, cmds chan<- game.Command, evts <-chan game.ServerEvent) *Client {
    ids := make(map[types.ActorID]struct{}, len(playerIDs))
    for _, id := range playerIDs {
        ids[id] = struct{}{}
    }
    return &Client{playerIDs: ids, cmds: cmds, evts: evts, logCap: 200}
}

// Next blocks until a ServerEvent arrives, updates and returns the Frame.
func (c *Client) Next() Frame {
    evt := <-c.evts
    c.applySnapshot(evt.Snapshot)
    return c.frame
}

// Attack sends an attack intent for the currently acting player-controlled actor.
// No-op if it is not a player-controlled actor's turn or there is no valid target.
func (c *Client) Attack() {
    if !c.isPlayerTurn() || c.targetID == types.InvalidActorID {
        return
    }
    c.cmds <- game.Command{
        ActorID: c.currentActor,
        Intent:  intent.IntentAttack{AttackerID: c.currentActor, DefenderID: c.targetID},
    }
}

// Wait passes the current player-controlled actor's turn.
// No-op if it is not a player-controlled actor's turn.
func (c *Client) Wait() {
    if !c.isPlayerTurn() {
        return
    }
    c.cmds <- game.Command{ActorID: c.currentActor, Intent: nil}
}

func (c *Client) isPlayerTurn() bool {
    _, ok := c.playerIDs[c.currentActor]
    return ok
}

func (c *Client) applySnapshot(snap game.Snapshot) {
    c.currentActor = snap.Combat.Current
    c.targetID = snap.Combat.PlayerTarget

    _, needsInput := c.playerIDs[c.currentActor]
    c.frame.NeedsInput = needsInput
    c.frame.Round = snap.Combat.Round
    c.frame.Mode = modeString(snap.Mode)

    // Actors in initiative order
    order := snap.Combat.Order
    if snap.Mode == game.ExplorationMode {
        order = snap.Exploration.Order
    }
    c.frame.Actors = c.frame.Actors[:0]
    for _, id := range order {
        a, ok := snap.Actors[id]
        if !ok {
            continue
        }
        _, isLocal := c.playerIDs[id]
        c.frame.Actors = append(c.frame.Actors, ActorFrame{
            Name:          a.Name,
            HP:            a.HP,
            MaxHP:         a.MaxHP,
            Dead:          a.Dead,
            IsPlayerControlled: isLocal,
            WeaponName:         a.WeaponName,
            ArmorName:     a.ArmorName,
        })
    }

    // Map: build glyph grid from world position relation
    w := snap.World
    glyphs := make([][]rune, w.Height)
    for y := range glyphs {
        glyphs[y] = make([]rune, w.Width)
        for x := range glyphs[y] {
            glyphs[y][x] = '.'
        }
    }
    for id, pos := range w.ActorPos {
        if pos.Y >= w.Height || pos.X >= w.Width {
            continue
        }
        a := snap.Actors[id]
        _, isLocal := c.playerIDs[id]
        switch {
        case a.Dead:
            glyphs[pos.Y][pos.X] = 'x'
        case isLocal:
            glyphs[pos.Y][pos.X] = '@'
        default:
            glyphs[pos.Y][pos.X] = 'E'
        }
    }
    c.frame.Map = MapFrame{Width: w.Width, Height: w.Height, Glyphs: glyphs}

    // Log: append, cap
    for _, e := range snap.Logs {
        c.frame.Log = append(c.frame.Log, LogEntry{Scope: e.Scope(), Kind: e.Kind()})
    }
    if len(c.frame.Log) > c.logCap {
        c.frame.Log = c.frame.Log[len(c.frame.Log)-c.logCap:]
    }
}

func modeString(m game.Mode) string {
    switch m {
    case game.CombatMode:
        return "combat"
    default:
        return "exploration"
    }
}
```

---

## Phase 3 — Wire `cmd/spsq/main.go`

```go
func main() {
    // ... existing setup through g.StartCombat(...) unchanged ...

    cmds := make(chan game.Command)
    evts := make(chan game.ServerEvent, 1)

    srv := game.NewServer(g, cmds, evts)
    go func() {
        if err := srv.Run(game.ServerCtx{}); err != nil {
            sink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: err.Error()})
        }
    }()

    // Pass all local player actor IDs — multi-player ready from the start.
    cl := client.New([]types.ActorID{ba.ID()}, cmds, evts)
    m := ui.NewModel(cl)
    if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
        panic(err)
    }
}
```

---

## Phase 4 — `internal/ui/` Package

The UI imports only `client`. No `game`, `intent`, `types`, or `trace` imports.

### `internal/ui/model.go`

```go
package ui

import (
    tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"
    "github.com/dbd/ShellQuest/internal/client"
)

type frameMsg struct{ frame client.Frame }

func waitForFrame(cl *client.Client) tea.Cmd {
    return func() tea.Msg { return frameMsg{frame: cl.Next()} }
}

type Model struct {
    cl            *client.Client
    frame         client.Frame
    width, height int
}

func NewModel(cl *client.Client) Model {
    return Model{cl: cl}
}

func (m Model) Init() tea.Cmd {
    return waitForFrame(m.cl)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.WindowSizeMsg:
        m.width, m.height = msg.Width, msg.Height

    case frameMsg:
        m.frame = msg.frame
        return m, waitForFrame(m.cl)

    case tea.KeyMsg:
        if !m.frame.NeedsInput {
            break // not a local player's turn; ignore key input
        }
        switch msg.String() {
        case "q", "ctrl+c":
            return m, tea.Quit
        case "f":
            go m.cl.Attack()
        case ".", " ":
            go m.cl.Wait()
        }
    }
    return m, nil
}

func (m Model) View() string {
    sideW := m.width / 4
    logW  := m.width / 4
    mapW  := m.width - sideW - logW

    return lipgloss.JoinHorizontal(lipgloss.Top,
        renderSidebar(m.frame, sideW, m.height),
        renderMap(m.frame, mapW, m.height),
        renderLog(m.frame, logW, m.height),
    )
}
```

### `internal/ui/sidebar.go`

```go
package ui

import (
    "fmt"
    "strings"

    "github.com/charmbracelet/lipgloss"
    "github.com/dbd/ShellQuest/internal/client"
)

func renderSidebar(frame client.Frame, width, height int) string {
    style := lipgloss.NewStyle().
        Width(width).Height(height).
        Border(lipgloss.NormalBorder(), false, true, false, false)

    var b strings.Builder
    for _, a := range frame.Actors {
        tag := ""
        if a.IsPlayerControlled { tag = " [P]" }
        fmt.Fprintf(&b, "%s%s\n", a.Name, tag)
        fmt.Fprintf(&b, "  HP: %d/%d\n", a.HP, a.MaxHP)
        if a.IsPlayerControlled {
            weapon := a.WeaponName
            if weapon == "" { weapon = "—" }
            armor := a.ArmorName
            if armor == "" { armor = "—" }
            fmt.Fprintf(&b, "  Weapon: %s\n", weapon)
            fmt.Fprintf(&b, "  Armor:  %s\n", armor)
        }
        b.WriteByte('\n')
    }

    return style.Render(b.String())
}
```

### `internal/ui/mapview.go`

```go
package ui

import (
    "strings"

    "github.com/charmbracelet/lipgloss"
    "github.com/dbd/ShellQuest/internal/client"
)

func renderMap(frame client.Frame, width, height int) string {
    style := lipgloss.NewStyle().Width(width).Height(height)

    var b strings.Builder
    for _, row := range frame.Map.Glyphs {
        for i, g := range row {
            b.WriteRune(g)
            if i < len(row)-1 {
                b.WriteByte(' ')
            }
        }
        b.WriteByte('\n')
    }
    b.WriteString("\nf=attack  .=wait  q=quit")

    return style.Render(b.String())
}
```

### `internal/ui/logview.go`

```go
package ui

import (
    "fmt"
    "strings"

    "github.com/charmbracelet/lipgloss"
    "github.com/dbd/ShellQuest/internal/client"
)

func renderLog(frame client.Frame, width, height int) string {
    style := lipgloss.NewStyle().
        Width(width).Height(height).
        Border(lipgloss.NormalBorder(), false, false, false, true)

    maxLines := height - 2
    if maxLines < 1 { maxLines = 1 }
    logs := frame.Log
    if len(logs) > maxLines {
        logs = logs[len(logs)-maxLines:]
    }

    var b strings.Builder
    for _, e := range logs {
        fmt.Fprintf(&b, "[%s] %s\n", e.Scope, e.Kind)
    }

    return style.Render(b.String())
}
```

---

## File Summary

### Modified

| File | Change |
|------|--------|
| `internal/game/game.go` | Add `capture *trace.CaptureSink`; wrap sink in `MultiSink` |
| `internal/game/snapshot.go` | Add `WorldSnapshot`, `CombatSnapshot.PlayerTarget`, `Logs`, weapon/armor names |
| `cmd/spsq/main.go` | Create `client.New([]ActorID{...})`, pass to `ui.NewModel`, run program |

### New

| File | Purpose |
|------|---------|
| `internal/client/client.go` | Frame/Action types; snapshot→Frame projection; Action→Command translation; multi-player routing |
| `internal/ui/model.go` | Bubbletea root model; input gated by `frame.NeedsInput` |
| `internal/ui/sidebar.go` | All actors in initiative order; marks local players and current turn |
| `internal/ui/mapview.go` | Grid from `frame.Map.Glyphs` |
| `internal/ui/logview.go` | Recent log entries |

### Dependency Rules

```
game    → domain/*, trace, rand, controller
client  → game, domain/intent, domain/types, trace
ui      → client, bubbletea, lipgloss   // nothing from game or domain
```

---

## Dependencies to Add

```
go get github.com/charmbracelet/bubbletea
go get github.com/charmbracelet/lipgloss
```

---

## Verification

1. `make build` — compiles cleanly
2. `./spsq` → TUI opens, all actors listed in sidebar in initiative order
3. Gorwin (AI) acts; log shows trace; UI does not accept key input during AI turn (`NeedsInput=false`)
4. Bobert's turn: `f` → attacks `PlayerTarget`; HP decrements; log shows roll
5. Add a second `PlayerController` in `main.go` and pass both IDs to `client.New` — the second actor's turn accepts input without any UI changes
6. `q` exits cleanly
