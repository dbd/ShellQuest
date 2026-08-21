package ebit

import (
	"image"
	"math"
	"sync/atomic"

	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
	"github.com/dbd/ShellQuest/internal/ui/ebit/components"
	"github.com/dbd/ShellQuest/internal/ui/ebit/sprite"
	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Game struct {
	cl               *client.Client
	sink             trace.Sink
	latestFrame      atomic.Pointer[client.Frame]
	lastFrame        *client.Frame
	rctx             RenderCtx
	ui               *ebitenui.UI
	pendingMove      bool
	pendingDX        int
	pendingDY        int
	pendingMoveTicks int
	camX             int
	camY             int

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
	targetHeaderText  *widget.Text
}

func NewGame(cl *client.Client, sink trace.Sink) (*Game, error) {
	s := deviceScale()
	face, err := loadFontFace(16 * s)
	if err != nil {
		return nil, err
	}
	sheet, err := loadSheet(sprite.SheetPaths.CharacterPath)
	if err != nil {
		return nil, err
	}
	borders, err := loadSheet(sprite.SheetPaths.BorderPath)
	if err != nil {
		return nil, err
	}
	dungeon, err := loadSheet(sprite.SheetPaths.DungeonTerrainPath)
	if err != nil {
		return nil, err
	}
	ui, err := loadSheet(sprite.SheetPaths.UiPath)
	if err != nil {
		return nil, err
	}
	statsSheet, err := loadSheet(sprite.SheetPaths.StatsPath)
	if err != nil {
		return nil, err
	}

	mw := ScreenWidth - sidebarW - logW - 4*panelGap
	h := int(math.Round(float64(ScreenHeight-2*panelGap) * s))

	rctx := RenderCtx{
		face:         face,
		sheet:        sheet,
		dungeonSheet: dungeon,
		borders:      borders,
		ui:           ui,
		stats:        statsSheet,
		panelNS:      components.NewPanelNineSlice(borders),
		scale:        s,
		mapImg:       eb.NewImage(int(math.Round(float64(mw)*s)), h),
	}

	g := &Game{cl: cl, sink: sink, rctx: rctx}

	sidebarC, sp := newSidebarPanel(g.rctx)
	sidebarC.GetWidget().MinWidth = int(math.Round(float64(sidebarW) * s))
	sidebarC.GetWidget().LayoutData = widget.RowLayoutData{Stretch: true}
	g.rctx.sidebarPanel = sp

	logC, lp := newLogPanel(g.rctx)
	logC.GetWidget().MinWidth = int(math.Round(float64(logW) * s))
	logC.GetWidget().LayoutData = widget.RowLayoutData{Stretch: true}
	g.rctx.logPanel = lp

	mapSize := func() (int, int) {
		b := g.rctx.mapImg.Bounds()
		return b.Dx(), b.Dy()
	}
	mapDraw := func(screen *eb.Image, at image.Point) {
		if !g.rctx.hasFrame {
			return
		}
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
		renderMap(g.rctx, g.camX, g.camY)
		op := &eb.DrawImageOptions{}
		op.GeoM.Translate(float64(at.X), float64(at.Y))
		screen.DrawImage(g.rctx.mapImg, op)
	}
	mapWidget := components.NewMapWidget(mapSize, mapDraw)
	mapWidget.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
	mapC := components.NewPanel(g.rctx.panelNS, widget.NewAnchorLayout())
	mapC.GetWidget().LayoutData = widget.RowLayoutData{Stretch: true}
	mapC.AddChild(mapWidget)

	root := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(panelGap),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(panelGap)),
		)),
	)
	root.AddChild(sidebarC, mapC, logC)

	g.ui = &ebitenui.UI{Container: root}

	// cl.Next() blocks on the server->client channel, which is a lossless
	// rendezvous (the server's send blocks until the client receives), so
	// this goroutine sees every frame in order with nothing dropped. Each
	// frame's Log is only that snapshot's delta (the server resets its
	// capture buffer after every snapshot), so history is accumulated here
	// — the one place guaranteed not to skip a frame — and stamped onto
	// each frame before publishing it. Update() only ever reads whichever
	// frame is latest in the atomic pointer, but whichever one that is
	// already carries the full merged history, not just its own delta.
	go func() {
		var log []trace.Event
		for {
			fp := cl.Next()
			log = append(log, fp.Log...)
			fp.Log = log
			g.latestFrame.Store(fp)
		}
	}()
	return g, nil
}

func (g *Game) Update() error {
	if fp := g.latestFrame.Load(); fp != nil && fp != g.lastFrame {
		g.lastFrame = fp
		g.cl.SetFrame(fp)
		g.rctx.frame = *fp
		g.rctx.hasFrame = true
		g.updateCamera()
		updateSidebarPanel(g.rctx)
		updateLogPanel(g.rctx)
	}
	if inpututil.IsKeyJustPressed(eb.KeyPageUp) {
		g.rctx.logPanel.scroll++
	}
	if inpututil.IsKeyJustPressed(eb.KeyPageDown) && g.rctx.logPanel.scroll > 0 {
		g.rctx.logPanel.scroll--
	}
	g.ui.Update()
	return g.handleInput(g.rctx.frame)
}

func (g *Game) Draw(screen *eb.Image) {
	screen.Fill(colorBackground)
	g.ui.Draw(screen)
}

func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	s := deviceScale()
	return int(float64(ScreenWidth) * s), int(float64(ScreenHeight) * s)
}

func (g *Game) updateCamera() {
	p, ok := g.cl.PlayerPos()
	if !ok {
		return
	}
	s := g.rctx.scale
	ts := int(math.Round(float64(tileSize) * s * tileZoom))
	cs := int(math.Round(float64(sprite.DefaultBorder.TopLeft.H) * s))
	mWidth := g.rctx.mapImg.Bounds().Dx()
	mHeight := g.rctx.mapImg.Bounds().Dy()
	viewWidth := (mWidth - 2*cs) / ts
	viewHeight := (mHeight - 2*cs) / ts
	worldWidth := g.rctx.frame.Map.Width
	worldHeight := g.rctx.frame.Map.Height
	g.camX = max(0, min(p.X-viewWidth/2, worldWidth-viewWidth))
	g.camY = max(0, min(p.Y-viewHeight/2, worldHeight-viewHeight))
}
