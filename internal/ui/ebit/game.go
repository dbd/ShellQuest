package ebit

import (
	"math"
	"sync/atomic"

	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/trace"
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
}

func NewGame(cl *client.Client, sink trace.Sink) (*Game, error) {
	s := deviceScale()
	face, err := loadFontFace(16 * s)
	if err != nil {
		return nil, err
	}
	sheet, err := loadSheet()
	if err != nil {
		return nil, err
	}
	borders, err := loadBorders()
	if err != nil {
		return nil, err
	}
	h := int(math.Round(float64(ScreenHeight) * s))
	g := &Game{
		cl:   cl,
		sink: sink,
		rctx: RenderCtx{
			face:       face,
			sheet:      sheet,
			borders:    borders,
			scale:      s,
			sidebarImg: eb.NewImage(int(math.Round(float64(sidebarW)*s)), h),
			mapImg:     eb.NewImage(int(math.Round(float64(mapW)*s)), h),
			logImg:     eb.NewImage(int(math.Round(float64(logW)*s)), h),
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
		g.rctx.frame = *fp
		g.rctx.hasFrame = true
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

	renderSidebar(g.rctx)
	screen.DrawImage(g.rctx.sidebarImg, nil)

	if g.rctx.hasFrame {
		renderMap(g.rctx)
		op := &eb.DrawImageOptions{}
		op.GeoM.Translate(math.Round(float64(sidebarW)*s), 0)
		screen.DrawImage(g.rctx.mapImg, op)
	}

	renderLogs(g.rctx)
	logOp := &eb.DrawImageOptions{}
	logOp.GeoM.Translate(math.Round(float64(sidebarW+mapW)*s), 0)
	screen.DrawImage(g.rctx.logImg, logOp)
}

func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	s := deviceScale()
	return int(float64(ScreenWidth) * s), int(float64(ScreenHeight) * s)
}
