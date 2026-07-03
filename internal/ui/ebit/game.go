package ebit

import (
	"math"
	"sync/atomic"

	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
	"github.com/dbd/ShellQuest/internal/ui/ebit/sprite"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Game struct {
	cl               *client.Client
	sink             trace.Sink
	latestFrame      atomic.Pointer[client.Frame]
	rctx             RenderCtx
	pendingMove      bool
	pendingDX        int
	pendingDY        int
	pendingMoveTicks int
	camX             int
	camY             int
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
	h := int(math.Round(float64(ScreenHeight-2*panelGap) * s))
	g := &Game{
		cl:   cl,
		sink: sink,
		rctx: RenderCtx{
			face:         face,
			sheet:        sheet,
			dungeonSheet: dungeon,
			borders:      borders,
			ui:           ui,
			stats:        statsSheet,
			scale:        s,
			mapImg:       eb.NewImage(int(math.Round(float64(mapW)*s)), h),
		},
	}
	go func() {
		for {
			g.latestFrame.Store(cl.Next())
		}
	}()
	return g, nil
}

func (g *Game) Update() error {
	if fp := g.latestFrame.Load(); fp != nil {
		g.cl.SetFrame(fp)
		g.rctx.frame = *fp
		g.rctx.hasFrame = true
		g.updateCamera()
	}
	if inpututil.IsKeyJustPressed(eb.KeyPageUp) {
		g.rctx.logScroll++
	}
	if inpututil.IsKeyJustPressed(eb.KeyPageDown) && g.rctx.logScroll > 0 {
		g.rctx.logScroll--
	}
	return g.handleInput(g.rctx.frame)
}

func (g *Game) Draw(screen *eb.Image) {
	s := g.rctx.scale
	screen.Fill(colorBackground)

	gapPx := math.Round(float64(panelGap) * s)

	renderSidebar(g.rctx)
	sidebarOp := &eb.DrawImageOptions{}
	sidebarOp.GeoM.Translate(gapPx, gapPx)
	screen.DrawImage(g.rctx.sidebarImg, sidebarOp)

	if g.rctx.hasFrame {
		g.rctx.TilePickPending = false
		g.rctx.CursorPos = types.Pos{}
		g.rctx.HighlightedTiles = nil
		renderMap(g.rctx, g.camX, g.camY)
		mapOp := &eb.DrawImageOptions{}
		mapOp.GeoM.Translate(math.Round(float64(panelGap+sidebarW+panelGap)*s), gapPx)
		screen.DrawImage(g.rctx.mapImg, mapOp)
	}

	renderLogs(g.rctx)
	logOp := &eb.DrawImageOptions{}
	logOp.GeoM.Translate(math.Round(float64(panelGap+sidebarW+panelGap+mapW+panelGap)*s), gapPx)
	screen.DrawImage(g.rctx.logImg, logOp)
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
	cs := int(math.Round(float64(bordersDef.TopLeft.H) * s))
	mWidth := g.rctx.mapImg.Bounds().Dx()
	mHeight := g.rctx.mapImg.Bounds().Dy()
	viewWidth := (mWidth - 2*cs) / ts
	viewHeight := (mHeight - 2*cs) / ts
	worldWidth := g.rctx.frame.Map.Width
	worldHeight := g.rctx.frame.Map.Height
	g.camX = max(0, min(p.X-viewWidth/2, worldWidth-viewWidth))
	g.camY = max(0, min(p.Y-viewHeight/2, worldHeight-viewHeight))
}
