package ebit

import (
	"image/color"

	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type Game struct {
	face  *text.GoTextFace
	sheet *eb.Image
}

func NewGame() (*Game, error) {
	face, err := loadFontFace(14)
	if err != nil {
		return nil, err
	}
	sheet, err := loadSheet()
	if err != nil {
		return nil, err
	}
	return &Game{face: face, sheet: sheet}, nil
}

func (g *Game) Update() error {
	if eb.IsKeyPressed(eb.KeyEscape) {
		return eb.Termination
	}
	return nil
}

func (g *Game) Draw(screen *eb.Image) {
	screen.Fill(color.RGBA{R: 15, G: 15, B: 20, A: 255})

	for i, id := range []TileID{TileFloor, TileWall, TilePlayer, TileEnemy, TileDead} {
		DrawTile(screen, g.sheet, id, DungeonRect.Min.X+i*TileSize, DungeonRect.Min.Y+8)
	}

	for i, line := range []string{"HP: 20/20", "Class: Wizard", "Round: 1"} {
		DrawText(screen, line, PanelRect.Min.X+8, PanelRect.Min.Y+8+i*18, g.face, color.White)
	}

	for i, line := range []string{"Combat started.", "Bobert attacks Gorwin."} {
		DrawText(screen, line, LogRect.Min.X+8, LogRect.Min.Y+8+i*18, g.face, color.White)
	}
}

func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	return ScreenWidth, ScreenHeight
}
