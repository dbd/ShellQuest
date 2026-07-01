package ebit

import (
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

const debugMask = false

var (
	mN  = types.MaskN
	mE  = types.MaskE
	mS  = types.MaskS
	mW  = types.MaskW
	mNE = types.MaskNE
	mNW = types.MaskNW
	mSE = types.MaskSE
	mSW = types.MaskSW

	WallTiles = map[types.TileKey]Sprite{
		// surrounded
		{Type: types.TileWall, Mask: types.MaskA}: dungeonTerrain.Ceiling.C,
		// ceiling edges (cardinal bits only)
		{Type: types.TileWall, Mask: mS | mE}:      dungeonTerrain.Ceiling.NW,
		{Type: types.TileWall, Mask: mS | mE | mW}: dungeonTerrain.Ceiling.N,
		{Type: types.TileWall, Mask: mS | mW}:      dungeonTerrain.Ceiling.NE,
		{Type: types.TileWall, Mask: mN | mE | mS}: dungeonTerrain.Ceiling.W,
		{Type: types.TileWall, Mask: mN | mW | mS}: dungeonTerrain.Ceiling.E,
		// inner corners
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNW | mSW | mSE}: dungeonTerrain.Ceiling.INE,
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNE | mSW | mSE}: dungeonTerrain.Ceiling.INW,
		// {Type: types.TileWall, Mask: mN | mE | mS | mW | mNW | mNE | mSW}: dungeonTerrain.Ceiling.ISE,
		// {Type: types.TileWall, Mask: mN | mE | mS | mW | mNW | mNE | mSE}: dungeonTerrain.Ceiling.ISW,
	}

	SpeciesTiles = map[types.SpeciesKey]Sprite{
		types.SpeciesGoblin: charsDef.Enemy,
	}
	PlayerTiles = map[string]Sprite{
		"dead":     charsDef.Dead,
		"isPlayer": charsDef.Player,
	}
)

func baseTileForPos(ctx RenderCtx, pos types.Pos) Sprite {
	tile := ctx.frame.Map.World.Tiles[pos]
	t := dungeonTerrain

	// Render the floor, this is the easy part
	if tile.Type != types.TileWall {
		for _, v := range t.Floor.Variants {
			if tile.Variant > v.Min && tile.Variant < v.Max {
				return v.Sprite
			}
		}
		return t.Floor.Default
	}
	// Create a mask for the cardinal directions
	cmask := tile.Mask & types.MaskC

	// If there is tile to the south (floor) then place a wall
	if cmask&types.MaskS == 0 {
		if cmask&types.MaskN == 0 {
			for _, v := range t.Wall.Singles {
				if tile.Variant > v.Min && tile.Variant < v.Max {
					return v.Sprite
				}
			}

		}
		return t.Wall.Face
	}

	// Since we have since "walls" and "ceiling" are walls in the
	// in the eyes of the map we need to know if the southern tiles
	// are actual walls to determine what sprite to use
	south := ctx.frame.Map.World.Tiles[pos.AddXY(0, 1)]
	southWest := ctx.frame.Map.World.Tiles[pos.AddXY(-1, 1)]
	southEast := ctx.frame.Map.World.Tiles[pos.AddXY(1, 1)]

	// The southern tile is wall
	if south.Mask&types.MaskS == 0 {
		// Create a mask for the south east and west tiles of
		// the current tile
		eMask := tile.Mask&types.MaskSE != 0
		wMask := tile.Mask&types.MaskSW != 0
		// If the is no tile to our west then use the southwest sprite
		if eMask && !wMask {
			return t.Ceiling.SW
			// If the is no tile to our east then use the southeast sprite
		} else if !eMask && wMask {
			return t.Ceiling.SE
		}
		// Return the default southern tile that joins the wall and
		// the ceiling
		return t.Ceiling.S
	}
	// If the tile to the southwest of the current tile is a wall
	// sprite we need to use the inner corner
	if tile.Mask&types.MaskSW != 0 && southWest.Mask&types.MaskS == 0 {
		return t.Ceiling.ISW
	}
	if tile.Mask&types.MaskSE != 0 && southEast.Mask&types.MaskS == 0 {
		return t.Ceiling.ISE
	}

	lMask := cmask
	if cmask == types.MaskC {
		lMask = tile.Mask
	}
	if s, ok := WallTiles[types.TileKey{Type: tile.Type, Mask: lMask}]; ok {
		return s
	}
	return t.Ceiling.C
}

func actorTileForPos(ctx RenderCtx, actorId types.ActorID) Sprite {
	af, ok := ctx.frame.ActorMap[actorId]
	if !ok {
		return charsDef.Dead
	}
	if af.IsPlayerControlled {
		if af.IsDead() {
			return PlayerTiles["dead"]
		}
		return PlayerTiles["isPlayer"]
	}
	if r, ok := SpeciesTiles[af.Species]; ok {
		return r
	}
	return charsDef.Dead
}

// drawTileMaskOverlay renders a 3×3 text grid showing which neighbour bits are
// set in tile.Mask. Each cell shows its abbreviation when set, spaces when not:
//
//	NW N NE
//	W     E
//	SW S SE
func drawTileMaskOverlay(dst *eb.Image, tile types.Tile, px, py int) {
	m := tile.Mask
	on := func(bit int, s, blank string) string {
		if m&bit != 0 {
			return s
		}
		return blank
	}
	rows := on(types.MaskNW, "NW", "  ") + " " + on(types.MaskN, "N", " ") + " " + on(types.MaskNE, "NE", "  ") + "\n" +
		on(types.MaskW, "W ", "  ") + " " + " " + " " + on(types.MaskE, " E", "  ") + "\n" +
		on(types.MaskSW, "SW", "  ") + " " + on(types.MaskS, "S", " ") + " " + on(types.MaskSE, "SE", "  ")
	ebitenutil.DebugPrintAt(dst, rows, px, py)
}

// renderTile draws the base tile sprite for pos and, when debugMask is true,
// overlays the neighbour-mask information.
func renderTile(ctx RenderCtx, pos types.Pos, dst *eb.Image, px, py int) {
	drawSprite(dst, ctx.dungeonSheet, baseTileForPos(ctx, pos), px, py, ctx.scale*tileZoom)
	if debugMask {
		drawTileMaskOverlay(dst, ctx.frame.Map.World.Tiles[pos], px, py)
	}
}
