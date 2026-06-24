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
	face             *text.GoTextFace
	sheet            *eb.Image
	cl               *client.Client
	latestFrame      atomic.Pointer[client.Frame]
	scale            float64
	logScroll        int
	pendingMove      bool
	pendingDX        int
	pendingDY        int
	pendingMoveTicks int
}

func NewGame(cl *client.Client) (*Game, error) {
	s := deviceScale()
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
	return g.handleInput(frame)
}

func (g *Game) Draw(screen *eb.Image) {
	s := g.scale
	frame := g.latestFrame.Load()
	screen.Fill(color.RGBA{R: 15, G: 15, B: 20, A: 255})

	renderSidebar(screen, frame, scaledRect(sidebarRect, s), g.face, s)
	if frame != nil {
		renderMap(screen, g.sheet, &frame.Map, scaledRect(mapRect, s), s)
	}
	renderLogs(screen, frame, scaledRect(logRect, s), g.face, s, g.logScroll)
}

func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	s := deviceScale()
	return int(float64(ScreenWidth) * s), int(float64(ScreenHeight) * s)
}
