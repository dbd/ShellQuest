package sprite

import (
	"image"
	_ "image/png"
)

// Sprite is a source region within a sprite sheet.
type Sprite struct {
	X, Y, W, H int
}

func (s Sprite) Rect() image.Rectangle {
	return image.Rect(s.X, s.Y, s.X+s.W, s.Y+s.H)
}

type Sheets struct {
	CharacterPath      string
	BorderPath         string
	DungeonTerrainPath string
	UiPath             string
	StatsPath          string
}

var (
	SheetPaths = Sheets{
		CharacterPath:      "assets/sprites/sprites.png",
		BorderPath:         "assets/sprites/borders.png",
		DungeonTerrainPath: "assets/sprites/dungeon-double.png",
		UiPath:             "assets/sprites/ui.png",
		StatsPath:          "assets/sprites/stats.png",
	}
)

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
type NineSliceSheet struct {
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
