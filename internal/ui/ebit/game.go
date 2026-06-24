package ebit

import (
	"image/color"

	"github.com/dbd/ShellQuest/internal/client"
	pcg_world "github.com/dbd/ShellQuest/internal/domain/procedural/world"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type Game struct {
	face     *text.GoTextFace
	sheet    *eb.Image
	mapFrame client.MapFrame
	scale    float64
}

func NewGame() (*Game, error) {
	s := eb.DeviceScaleFactor()
	face, err := loadFontFace(16 * s)
	if err != nil {
		return nil, err
	}
	sheet, err := loadSheet()
	if err != nil {
		return nil, err
	}

	seed := rand.NewUInt64()
	rng := rand.NewSeeded(seed)
	spec := types.WorldGenerationSpec{
		Width:      60,
		Height:     60,
		FillRatio:  0.40,
		Iterations: 6,
		Algo:       types.WorldCellularAutomata,
		Seed:       seed,
	}
	gen := pcg_world.WorldGenerator{Spec: spec, Rng: rng}
	gw, err := gen.Generate()
	if err != nil {
		return nil, err
	}

	frame := client.MapFrame{World: gw.World}
	return &Game{face: face, sheet: sheet, mapFrame: frame, scale: s}, nil
}

func (g *Game) Update() error {
	if eb.IsKeyPressed(eb.KeyEscape) {
		return eb.Termination
	}
	return nil
}

func (g *Game) Draw(screen *eb.Image) {
	s := g.scale
	screen.Fill(color.RGBA{R: 15, G: 15, B: 20, A: 255})

	DrawSidebar(screen, ScaledRect(SidebarRect, s), g.face, s)
	DrawMapView(screen, g.sheet, &g.mapFrame, ScaledRect(DungeonRect, s), s)
	DrawLogs(screen, ScaledRect(LogRect, s), g.face, s)
}

func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	s := eb.DeviceScaleFactor()
	return int(float64(ScreenWidth) * s), int(float64(ScreenHeight) * s)
}
