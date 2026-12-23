package ebit

import (
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"github.com/dbd/ShellQuest/internal/domain/area"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/ui/ebit/components"
	"github.com/dbd/ShellQuest/internal/ui/ebit/sprite"
)

var (
	mN  = types.MaskN
	mE  = types.MaskE
	mS  = types.MaskS
	mW  = types.MaskW
	mNE = types.MaskNE
	mNW = types.MaskNW
	mSE = types.MaskSE
	mSW = types.MaskSW

	SpeciesTiles = map[types.SpeciesKey]sprite.Sprite{
		types.SpeciesGoblin: sprite.Characters.Enemy,
	}
	PlayerTiles = map[string]sprite.Sprite{
		"dead":     sprite.Characters.Dead,
		"isPlayer": sprite.Characters.Player,
	}
)

func baseTileForPos(ctx RenderCtx, pos types.Pos) sprite.Sprite {
	tile := ctx.frame.Map.Area.Tiles[pos]
	t := sprite.DungeonTerrain

	if tile.Type != types.TileWall {
		for _, v := range t.Floor.Variants {
			if tile.Variant > v.Min && tile.Variant < v.Max {
				return v.Sprite
			}
		}
		return t.Floor.Default
	}

	cmask := tile.Mask & types.MaskC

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

	south := ctx.frame.Map.Area.Tiles[pos.AddXY(0, 1)]
	southWest := ctx.frame.Map.Area.Tiles[pos.AddXY(-1, 1)]
	southEast := ctx.frame.Map.Area.Tiles[pos.AddXY(1, 1)]
	west := ctx.frame.Map.Area.Tiles[pos.AddXY(-1, 0)]
	east := ctx.frame.Map.Area.Tiles[pos.AddXY(1, 0)]

	// Face checks: a neighbor is a face when it is a wall with no wall to its south.
	southFace := south.Mask&types.MaskS == 0
	westFace := tile.Mask&mW != 0 && west.Mask&types.MaskS == 0
	eastFace := tile.Mask&mE != 0 && east.Mask&types.MaskS == 0
	swFace := tile.Mask&mSW != 0 && southWest.Mask&types.MaskS == 0
	seFace := tile.Mask&mSE != 0 && southEast.Mask&types.MaskS == 0

	// A face neighbor is "single" (no ceiling backing it) when it also has
	// no wall to its north. The current tile's NW/NE diagonal bit is the
	// same tile as the north-of-west / north-of-east neighbor.
	westSingle := westFace && tile.Mask&mNW == 0
	eastSingle := eastFace && tile.Mask&mNE == 0

	switch {
	// South neighbor is a wall face: south ceiling edge.
	case southFace:
		switch {
		case tile.Mask&mSE != 0 && tile.Mask&mSW == 0:
			return t.Ceiling.SW
		case tile.Mask&mSW != 0 && tile.Mask&mSE == 0:
			return t.Ceiling.SE
		default:
			return t.Ceiling.S
		}

	// West neighbor is a single wall face: no ceiling connects through it.
	case westSingle:
		return t.Ceiling.W

	// East neighbor is a single wall face.
	case eastSingle:
		return t.Ceiling.E

	// West neighbor is a (connected) wall face: treat west as visually open.
	case westFace:
		return t.Ceiling.W

	// East neighbor is a (connected) wall face.
	case eastFace:
		return t.Ceiling.E

	// SW diagonal neighbor is a wall face: inner SW corner.
	case swFace:
		return t.Ceiling.ISW

	// SE diagonal neighbor is a wall face: inner SE corner.
	case seFace:
		return t.Ceiling.ISE

	// Structural inner corners: all four cardinals set, one diagonal open.
	case tile.Mask == mN|mE|mS|mW|mNW|mSW|mSE:
		return t.Ceiling.INE
	case tile.Mask == mN|mE|mS|mW|mNE|mSW|mSE:
		return t.Ceiling.INW

	// Ceiling edges: matched on cardinal bits only (diagonals ignored).
	case cmask == mS|mE:
		return t.Ceiling.NW
	case cmask == mS|mE|mW:
		return t.Ceiling.N
	case cmask == mS|mW:
		return t.Ceiling.NE
	case cmask == mN|mE|mS:
		return t.Ceiling.W
	case cmask == mN|mW|mS:
		return t.Ceiling.E

	default:
		return t.Ceiling.C
	}
}

func actorTileForPos(ctx RenderCtx, actorId types.ActorID) sprite.Sprite {
	af, ok := ctx.frame.ActorMap[actorId]
	if !ok {
		return sprite.Characters.Dead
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
	return sprite.Characters.Dead
}

// drawTileMaskOverlay renders a 3×3 text grid showing which neighbour bits are
// set in tile.Mask. Each cell shows its abbreviation when set, spaces when not:
//
//	NW N NE
//	W     E
//	SW S SE
func drawTileMaskOverlay(dst *eb.Image, tile area.Tile, px, py int) {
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
	components.DrawSprite(dst, ctx.dungeonSheet, baseTileForPos(ctx, pos), px, py, ctx.scale*tileZoom)
	if ctx.frame.Debug {
		drawTileMaskOverlay(dst, ctx.frame.Map.Area.Tiles[pos], px, py)
	}
}
