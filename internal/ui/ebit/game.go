package ebit

import (
	"image/color"
	"sync/atomic"

	"github.com/dbd/ShellQuest/internal/client"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type Game struct {
	face        *text.GoTextFace
	sheet       *eb.Image
	cl          *client.Client
	latestFrame atomic.Pointer[client.Frame]
	scale       float64
	logScroll   int
}

func NewGame(cl *client.Client) (*Game, error) {
	s := eb.DeviceScaleFactor()
	face, err := loadFontFace(16 * s)
	if err != nil {
		return nil, err
	}
	sheet, err := loadSheet()
	if err != nil {
		return nil, err
	}
	g := &Game{face: face, sheet: sheet, cl: cl, scale: s}
	go func() {
		for {
			f := cl.Next()
			g.latestFrame.Store(f)
		}
	}()
	return g, nil
}

func (g *Game) Update() error {
	frame := g.latestFrame.Load()
	if inpututil.IsKeyJustPressed(eb.KeyPageUp) {
		g.logScroll++
	}
	if inpututil.IsKeyJustPressed(eb.KeyPageDown) && g.logScroll > 0 {
		g.logScroll--
	}
	return handleInput(g.cl, frame)
}

func (g *Game) Draw(screen *eb.Image) {
	s := g.scale
	frame := g.latestFrame.Load()
	screen.Fill(color.RGBA{R: 15, G: 15, B: 20, A: 255})

	DrawSidebar(screen, frame, ScaledRect(SidebarRect, s), g.face, s)
	if frame != nil {
		DrawMapView(screen, g.sheet, &frame.Map, ScaledRect(DungeonRect, s), s)
	}
	DrawLogs(screen, frame, ScaledRect(LogRect, s), g.face, s, g.logScroll)
}

func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	s := eb.DeviceScaleFactor()
	return int(float64(ScreenWidth) * s), int(float64(ScreenHeight) * s)
}
