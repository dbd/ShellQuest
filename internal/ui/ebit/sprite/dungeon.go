package sprite

var DungeonTerrain = TerrainSheet{
	Floor: FloorSprites{
		Default: Sprite{X: 64, Y: 0, W: 16, H: 16},
		Variants: []Variant{
			{
				Sprite: Sprite{X: 0, Y: 0, W: 16, H: 16},
				Min:    0.0,
				Max:    0.15,
			},
			{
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
			{Sprite: Sprite{X: 48, Y: 0, W: 16, H: 16},
				Min: 0.0,
				Max: 1.0,
			},
		},
	},
}
