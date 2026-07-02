# ebitenui Panel Integration

## Context

The ebit UI currently draws three panels (sidebar, map, log) by manually blitting
pixel-positioned text and sprites into fixed `*eb.Image` buffers, using hardcoded
constants for layout math. This approach won't scale: the sidebar is gaining more
stat rows, a hotbar with button + sprite widgets is planned, and popup pickers
(spell / target / location) are coming. All of those need real widget primitives —
hit-testing, layout, retained state.

This branch converts the three panel shells and `renderPlayerStats` to ebitenui's
retained-mode widget tree. The existing `renderMap` tile-drawing code is preserved
and wrapped in a custom `MapWidget`. A custom `SpriteText` widget is introduced so
sprite-icon stat lines work in the widget tree and can be reused in the log panel
later. Border drawing is delegated to ebitenui via a shared `newPanelNineSlice`
helper, making popup panels trivial to add later.

Scope: sidebar panel, map panel, log panel shells + `renderPlayerStats`. No new
features; log keeps its existing scrolling logic. Hotbar and popup panels are
explicitly out of scope.

---

## Step 1 — `go.mod`: add ebitenui dependency ✅ Done

```
go get github.com/ebitenui/ebitenui
go mod tidy
```

Import paths used throughout:
```go
"github.com/ebitenui/ebitenui"
euimage "github.com/ebitenui/ebitenui/image"
"github.com/ebitenui/ebitenui/widget"
```

Tests pass: dependency-only change, nothing in the package has changed yet.

---

## Step 2 — `internal/ui/ebit/widget.go` (new file): panel helpers + SpriteText widget ✅ Done

### `newPanelNineSlice`

Converts the existing `borders.png` (loaded via `loadBorders()`) into ebitenui's
`*euimage.NineSlice`. Corner size is 16 px, matching `bordersDef.TopLeft.{W,H}`.

```go
func newPanelNineSlice(img *eb.Image) *euimage.NineSlice {
    w, h := img.Bounds().Dx(), img.Bounds().Dy()
    return euimage.NewNineSlice(img, [3]int{16, w - 32, 16}, [3]int{16, h - 32, 16})
}
```

### `newPanel`

Reusable factory for any bordered container — sidebar, log, and future popups all
call this.

```go
func newPanel(ns *euimage.NineSlice, layout widget.Layouter, opts ...widget.ContainerOpt) *widget.Container {
    base := []widget.ContainerOpt{
        widget.ContainerOpts.BackgroundImage(ns),
        widget.ContainerOpts.Layout(layout),
    }
    return widget.NewContainer(append(base, opts...)...)
}
```

### `SpriteText` widget

Minimum custom widget interface: `HasWidget`, `PreferredSizer`, `Locateable`,
`Validate`, `Renderer`, `Updater`. Reuses the existing `drawIconText` function —
called with `dst = screen` and `x, y = s.rect.Min.X, s.rect.Min.Y`.

```go
type SpriteText struct {
    w     *widget.Widget
    rect  image.Rectangle  // std image, not ebiten
    Sheet *eb.Image
    Icon  Sprite
    Text  string
    Face  *text.GoTextFace
    Color color.Color
    Scale float64
}

func NewSpriteText(sheet *eb.Image, icon Sprite, face *text.GoTextFace, scale float64) *SpriteText

func (s *SpriteText) GetWidget() *widget.Widget         { return s.w }
func (s *SpriteText) PreferredSize() (int, int)         { h := int(20 * s.Scale); return h * 5, h }
func (s *SpriteText) SetLocation(r image.Rectangle)     { s.rect = r; s.w.Rect = r }
func (s *SpriteText) Validate()                         {}
func (s *SpriteText) Render(screen *eb.Image) {
    s.w.Render(screen)
    if s.Text != "" {
        drawIconText(screen, s.Sheet, s.Icon, s.Text,
            s.rect.Min.X, s.rect.Min.Y, s.rect.Dy(), s.Face, s.Color)
    }
}
func (s *SpriteText) Update(upd *widget.UpdateObject) { s.w.Update(upd) }
```

Tests pass: new file, no existing code changed.

---

## Step 3 — `internal/ui/ebit/render.go`: remove panel image fields from RenderCtx

Remove `sidebarImg` and `logImg`. Keep `mapImg` — it remains the intermediate tile
buffer drawn into by `renderMap` and blitted by `MapWidget`.

```go
type RenderCtx struct {
    hasFrame         bool
    frame            client.Frame
    face             *text.GoTextFace
    sheet            *eb.Image
    dungeonSheet     *eb.Image
    borders          *eb.Image
    ui               *eb.Image
    stats            *eb.Image
    scale            float64
    logScroll        int
    mapImg           *eb.Image          // kept: tile buffer
    TilePickPending  bool
    CursorPos        types.Pos
    HighlightedTiles map[types.Pos]bool
}
```

Tests pass: compile errors will surface every call site that referenced the removed
fields; fix them in subsequent steps.

---

## Step 4 — `internal/ui/ebit/widget.go`: MapWidget

Add `MapWidget` to the same file as the other widget helpers.

`MapWidget` holds a `*RenderCtx` pointer (to `&g.rctx`) and `*int` pointers to
`g.camX`, `g.camY`. Its `Render` method clears `rctx.mapImg`, calls the existing
`renderMap`, then blits the buffer to screen at `m.rect.Min`.

```go
type MapWidget struct {
    w    *widget.Widget
    rect image.Rectangle
    rctx *RenderCtx
    camX *int
    camY *int
}

func (m *MapWidget) GetWidget() *widget.Widget        { return m.w }
func (m *MapWidget) PreferredSize() (int, int) {
    b := m.rctx.mapImg.Bounds()
    return b.Dx(), b.Dy()
}
func (m *MapWidget) SetLocation(r image.Rectangle)    { m.rect = r; m.w.Rect = r }
func (m *MapWidget) Validate()                        {}
func (m *MapWidget) Render(screen *eb.Image) {
    m.w.Render(screen)
    if m.rctx.hasFrame {
        m.rctx.TilePickPending = false
        m.rctx.CursorPos = types.Pos{}
        m.rctx.HighlightedTiles = nil
        renderMap(*m.rctx, *m.camX, *m.camY)
        op := &eb.DrawImageOptions{}
        op.GeoM.Translate(float64(m.rect.Min.X), float64(m.rect.Min.Y))
        screen.DrawImage(m.rctx.mapImg, op)
    }
}
func (m *MapWidget) Update(upd *widget.UpdateObject) { m.w.Update(upd) }
```

`newMapWidget(rctx *RenderCtx, camX, camY *int) *MapWidget` — constructs with a
bare `widget.NewWidget()` call.

`renderMap` in `mapview.go` is unchanged.

Tests pass: MapWidget compiles standalone; renderMap is unchanged.

---

## Step 5 — `internal/ui/ebit/sidebar.go`: replace renderSidebar / renderPlayerStats

### `sidebarWidgets` struct

Holds references to all mutable widgets so they can be updated each frame without
rebuilding the tree.

```go
type sidebarWidgets struct {
    name           *widget.Label
    classContainer *widget.Container   // children rebuilt per frame
    str, dex       *SpriteText
    con, int_      *SpriteText
    wis, cha       *SpriteText
    hp             *widget.Label
    weapon         *widget.Label
    mode           *widget.Label
    round          *widget.Label
    actorContainer *widget.Container   // children rebuilt per frame
}
```

### `newSidebarContainer`

```go
func newSidebarContainer(
    ns *euimage.NineSlice,
    face *text.GoTextFace,
    statsSheet *eb.Image,
    scale float64,
) (*widget.Container, sidebarWidgets)
```

Layout: vertical `RowLayout` with padding equal to the border inset (16 px × scale)
plus 4 scaled pixels, spacing 0.

Divider between name/classes and stats: a `Container` with a 2 px min height and
`euimage.NewNineSliceColor(color.RGBA{218, 200, 182, 255})` as background.

Stat pair rows (STR/DEX, CON/INT, WIS/CHA): each pair lives in a horizontal
`RowLayout` container holding two `SpriteText` widgets side by side.

### `updateSidebarWidgets`

```go
func updateSidebarWidgets(sw *sidebarWidgets, frame client.Frame, face *text.GoTextFace)
```

Called from `Game.Update` after the frame is stored. Updates:
- `sw.name.Label`, `sw.hp.Label`, `sw.weapon.Label`
- `sw.mode.Label`, `sw.round.Label`
- Each `SpriteText.Text` for stat pairs (e.g. `fmt.Sprintf("STR %d", a.Stats.Str)`)
- Rebuilds `classContainer` children from `a.Classes` via `RemoveChildren` + re-add
- Rebuilds `actorContainer` children from `frame.Actors` (preserving the `>` prefix
  for the current actor and `hpColor` for each row)

Delete: `renderSidebar`, `renderPlayerStats`, `renderStatLine`, `renderStatPair`.

Tests pass: all deleted functions were unexported; no callers outside this file.

---

## Step 6 — `internal/ui/ebit/logs.go`: replace renderLogs

### `logWidgets` type

```go
type logWidgets struct {
    labels []*widget.Label
}
```

### `newLogContainer`

Pre-allocates `maxLogLines = 30` hidden `widget.Label` widgets in a vertical
`RowLayout` inside a panel container. Returns the container + `logWidgets`.

```go
func newLogContainer(ns *euimage.NineSlice, face *text.GoTextFace, maxLines int) (*widget.Container, logWidgets)
```

Each label starts hidden via `widget.WidgetOpts.Visibility(widget.Visibility_Hide)`.

### `updateLogWidgets`

```go
func updateLogWidgets(lw *logWidgets, frame client.Frame, scroll int)
```

Calls existing `buildLogLines(frame)`, computes the visible window (same math as
current `renderLogs`), then for each pre-allocated label: sets text and color for
visible rows, hides the rest. Color is applied via `label.Color.Idle = clr` and a
relayout request.

`buildLogLines`, `logLine`, `actorName` are unchanged.

Delete: `renderLogs`.

Tests pass: `buildLogLines` is unchanged; only rendering path changes.

---

## Step 7 — `internal/ui/ebit/game.go`: wire ebitenui into the game loop

### `Game` struct additions

```go
type Game struct {
    // ... existing fields ...
    ui *ebitenui.UI
    sw sidebarWidgets
    lw logWidgets
}
```

### `NewGame`

Replace the per-panel `eb.NewImage` calls with the ebitenui tree build:

```go
panelNS := newPanelNineSlice(borders)
s := deviceScale()
h := int(math.Round(float64(ScreenHeight-2*panelGap) * s))

sidebarC, sw := newSidebarContainer(panelNS, face, statsSheet, s)
mapWidget := newMapWidget(&g.rctx, &g.camX, &g.camY)
mapC := newPanel(panelNS, widget.NewAnchorLayout())
mapC.AddChild(mapWidget)
logC, lw := newLogContainer(panelNS, face, 30)

root := widget.NewContainer(
    widget.ContainerOpts.Layout(widget.NewRowLayout(
        widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
        widget.RowLayoutOpts.Spacing(panelGap),
        widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(panelGap)),
    )),
)
root.AddChild(sidebarC, mapC, logC)

g.ui = &ebitenui.UI{Container: root}
g.sw = sw
g.lw = lw
```

`mapImg` is still created in `RenderCtx` at its existing size — it's the tile buffer,
not a panel surface. `sidebarImg` and `logImg` are removed from the initializer.

### `Update`

```go
func (g *Game) Update() error {
    if fp := g.latestFrame.Load(); fp != nil {
        g.cl.SetFrame(fp)
        g.rctx.frame = *fp
        g.rctx.hasFrame = true
        g.updateCamera()
        updateSidebarWidgets(&g.sw, g.rctx.frame, g.rctx.face)
        updateLogWidgets(&g.lw, g.rctx.frame, g.rctx.logScroll)
    }
    // PageUp/PageDown scroll keys unchanged
    g.ui.Update()
    return g.handleInput(g.rctx.frame)
}
```

### `Draw`

```go
func (g *Game) Draw(screen *eb.Image) {
    screen.Fill(colorBackground)
    g.ui.Draw(screen)
}
```

All manual blit calls (`sidebarOp`, `mapOp`, `logOp`) are removed.

Tests pass: the manual render path is fully replaced.

---

## Step 8 — `internal/ui/ebit/layout.go`: remove obsolete derived constant

Remove `mapW` (it was only needed for `eb.NewImage` sizing; ebitenui fills the
remaining horizontal space). Keep `tileSize`, `ScreenWidth`, `ScreenHeight`,
`panelGap`, `sidebarW`, `logW`, `tileZoom`, and `deviceScale`.

Tests pass: only `mapW` had no callers after Step 4 removed the last reference.

---

## Critical Files

| Step | File | Change |
|------|------|--------|
| 1 | `go.mod` / `go.sum` | add ebitenui |
| 2, 4 | `internal/ui/ebit/widget.go` | new: `newPanelNineSlice`, `newPanel`, `SpriteText`, `MapWidget` |
| 3 | `internal/ui/ebit/render.go` | remove `sidebarImg`, `logImg` from `RenderCtx` |
| 5 | `internal/ui/ebit/sidebar.go` | replace render funcs with widget factory + updater |
| 6 | `internal/ui/ebit/logs.go` | replace `renderLogs` with widget factory + updater |
| 7 | `internal/ui/ebit/game.go` | add `ui`, `sw`, `lw` to `Game`; rewrite `NewGame`, `Update`, `Draw` |
| 8 | `internal/ui/ebit/layout.go` | remove `mapW` |

---

## Verification

```
go test ./...
go build ./...
```

Manual smoke test:
1. `go run ./cmd/espsq` — game launches without panic
2. Three panels render with the nine-slice border (no regression on border appearance)
3. Sidebar shows player name, divider line, STR/DEX/CON/INT/WIS/CHA rows with sprite
   icons, HP, weapon name
4. Log panel shows colored combat lines; PageUp/PageDown still scrolls
5. Map renders tile sprites and actor sprites at the correct position; camera follows
   the player
