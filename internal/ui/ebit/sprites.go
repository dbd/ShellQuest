package ebit

import (
	"image"
	"image/color"
	_ "image/png"
	"math"

	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Sprite is a source region within a sprite sheet.
type Sprite struct {
	X, Y, W, H int
}

func (s Sprite) rect() image.Rectangle {
	return image.Rect(s.X, s.Y, s.X+s.W, s.Y+s.H)
}

type Variant struct {
	Sprite Sprite
	Min    float32
	Max    float32
}

type FloorSprites struct {
	Default  Sprite
	Variants []Variant
}

type CeilingSprites struct {
	NW, N, NE Sprite
	W, C, E   Sprite
	SW, S, SE Sprite
	INW, INE  Sprite
	ISW, ISE  Sprite
}

type WallSprites struct {
	Face    Sprite
	Singles []Variant
}

type TerrainSheet struct {
	Floor   FloorSprites
	Ceiling CeilingSprites
	Wall    WallSprites
}

// NineSlice defines a 9-part border sprite sheet.
type NineSlice struct {
	TopLeft     Sprite
	Top         Sprite
	TopRight    Sprite
	Left        Sprite
	Center      Sprite
	Right       Sprite
	BottomLeft  Sprite
	Bottom      Sprite
	BottomRight Sprite
}

// CharacterSheet defines character sprites.
type CharacterSheet struct {
	Player Sprite
	Enemy  Sprite
	Dead   Sprite
}

// UiSheet defines ui element sprites
type UiSheet struct {
	Shield Sprite
}

// StatsSheet defines ui element sprites
type StatsSheet struct {
	Str Sprite
	Con Sprite
	Wis Sprite
	Dex Sprite
	Cha Sprite
	Int Sprite
}

var statsDef = StatsSheet{
	Wis: Sprite{X: 0, Y: 0, W: 32, H: 32},
	Str: Sprite{X: 32, Y: 0, W: 32, H: 32},
	Int: Sprite{X: 64, Y: 0, W: 32, H: 32},
	Dex: Sprite{X: 96, Y: 0, W: 32, H: 32},
	Con: Sprite{X: 0, Y: 32, W: 32, H: 32},
	Cha: Sprite{X: 32, Y: 32, W: 32, H: 32},
}

// var uiDef = UiSheet{
// 	Shield: Sprite{X: 0, Y: 0, W: 16, H: 16},
// }

var dungeonTerrain = TerrainSheet{
	Floor: FloorSprites{
		Default: Sprite{X: 64, Y: 0, W: 16, H: 16},
		Variants: []Variant{
			Variant{
				Sprite: Sprite{X: 0, Y: 0, W: 16, H: 16},
				Min:    0.0,
				Max:    0.15,
			},
			Variant{
				Sprite: Sprite{X: 16, Y: 0, W: 16, H: 16},
				Min:    0.15,
				Max:    0.3,
			},
		},
	},
	Ceiling: CeilingSprites{
		NW:  Sprite{X: 0, Y: 16, W: 16, H: 16},
		N:   Sprite{X: 16, Y: 16, W: 16, H: 16},
		NE:  Sprite{X: 32, Y: 16, W: 16, H: 16},
		W:   Sprite{X: 0, Y: 32, W: 16, H: 16},
		C:   Sprite{X: 16, Y: 32, W: 16, H: 16},
		E:   Sprite{X: 32, Y: 32, W: 16, H: 16},
		SW:  Sprite{X: 0, Y: 48, W: 16, H: 16},
		S:   Sprite{X: 16, Y: 48, W: 16, H: 16},
		SE:  Sprite{X: 32, Y: 48, W: 16, H: 16},
		ISE: Sprite{X: 0, Y: 64, W: 16, H: 16},
		ISW: Sprite{X: 16, Y: 64, W: 16, H: 16},
		INE: Sprite{X: 0, Y: 80, W: 16, H: 16},
		INW: Sprite{X: 16, Y: 80, W: 16, H: 16},
	},
	Wall: WallSprites{
		Face: Sprite{X: 32, Y: 0, W: 16, H: 16},
		Singles: []Variant{
			Variant{Sprite: Sprite{X: 48, Y: 0, W: 16, H: 16},
				Min: 0.0,
				Max: 1.0,
			},
		},
	},
}

var bordersDef = NineSlice{
	TopLeft:     Sprite{X: 0, Y: 0, W: 16, H: 16},
	Top:         Sprite{X: 16, Y: 0, W: 16, H: 16},
	TopRight:    Sprite{X: 32, Y: 0, W: 16, H: 16},
	Left:        Sprite{X: 0, Y: 16, W: 16, H: 16},
	Center:      Sprite{X: 16, Y: 16, W: 16, H: 16},
	Right:       Sprite{X: 32, Y: 16, W: 16, H: 16},
	BottomLeft:  Sprite{X: 0, Y: 32, W: 16, H: 16},
	Bottom:      Sprite{X: 16, Y: 32, W: 16, H: 16},
	BottomRight: Sprite{X: 32, Y: 32, W: 16, H: 16},
}

var charsDef = CharacterSheet{
	Player: Sprite{X: 0, Y: 0, W: 16, H: 32},
	Enemy:  Sprite{X: 16, Y: 0, W: 16, H: 32},
	Dead:   Sprite{X: 32, Y: 0, W: 16, H: 32},
}

func loadSheet() (*eb.Image, error) {
	f, err := assetFS.Open("assets/sprites/sprites.png")
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return eb.NewImageFromImage(img), f.Close()
}

func loadBorders() (*eb.Image, error) {
	f, err := assetFS.Open("assets/sprites/borders.png")
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return eb.NewImageFromImage(img), f.Close()
}

func loadDungeon() (*eb.Image, error) {
	f, err := assetFS.Open("assets/sprites/dungeon-double.png")
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return eb.NewImageFromImage(img), f.Close()
}

func loadUi() (*eb.Image, error) {
	f, err := assetFS.Open("assets/sprites/ui.png")
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return eb.NewImageFromImage(img), f.Close()
}

func loadStats() (*eb.Image, error) {
	f, err := assetFS.Open("assets/sprites/stats.png")
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return eb.NewImageFromImage(img), f.Close()
}

func drawIconText(dst, sheet *eb.Image, icon Sprite, s string, x, y, iconH int, face *text.GoTextFace, clr color.Color) {
	iconScale := float64(iconH) / float64(icon.W)
	iconPx := int(math.Round(float64(icon.W) * iconScale))
	drawSprite(dst, sheet, icon, x, y, iconScale)
	drawText(dst, s, x+iconPx+4, y, face, clr)
}

func drawSprite(dst, sheet *eb.Image, s Sprite, px, py int, scale float64) {
	sub := sheet.SubImage(s.rect()).(*eb.Image)
	op := &eb.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(px), float64(py))
	dst.DrawImage(sub, op)
}

func drawNineSlice(dst, sheet *eb.Image, ns NineSlice, x, y, w, h int, scale float64) {
	cw := int(math.Round(float64(ns.TopLeft.W) * scale))
	ch := int(math.Round(float64(ns.TopLeft.H) * scale))

	blit := func(s Sprite, dx, dy, dw, dh int) {
		if dw <= 0 || dh <= 0 {
			return
		}
		src := sheet.SubImage(s.rect()).(*eb.Image)
		op := &eb.DrawImageOptions{}
		op.GeoM.Scale(float64(dw)/float64(s.W), float64(dh)/float64(s.H))
		op.GeoM.Translate(float64(x+dx), float64(y+dy))
		dst.DrawImage(src, op)
	}

	blit(ns.Center, cw, ch, w-2*cw, h-2*ch)
	blit(ns.TopLeft, 0, 0, cw, ch)
	blit(ns.TopRight, w-cw, 0, cw, ch)
	blit(ns.BottomLeft, 0, h-ch, cw, ch)
	blit(ns.BottomRight, w-cw, h-ch, cw, ch)
	blit(ns.Top, cw, 0, w-2*cw, ch)
	blit(ns.Bottom, cw, h-ch, w-2*cw, ch)
	blit(ns.Left, 0, ch, cw, h-2*ch)
	blit(ns.Right, w-cw, ch, cw, h-2*ch)
}
