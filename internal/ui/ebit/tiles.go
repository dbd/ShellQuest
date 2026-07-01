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

	BaseTiles = map[types.TileType]Sprite{
		types.TileFloor:  dungeonDef.Floor,
		types.TileGround: dungeonDef.Floor,
		types.TileVoid:   dungeonDef.Floor,
	}

	// WallTiles maps a TileKey{TileWall, mask} to a box-drawing character.
	// Non-all-cardinal keys use only cardinal bits; all-4-cardinal keys use the
	// full 8-bit mask so diagonal openings select the correct inner corner.
	WallTiles = map[types.TileKey]Sprite{
		// surrounded
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNW | mNE | mSW | mSE}: dungeonDef.Top,

		// Inner corners
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNW | mNE | mSW}: dungeonDef.TopISE,
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNW | mNE | mSE}: dungeonDef.TopISW,
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNW | mSW | mSE}: dungeonDef.TopINE,
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNE | mSW | mSE}: dungeonDef.TopINW,

		// edges (cardinal bits only — lookup strips diagonals before matching)
		{Type: types.TileWall, Mask: mS | mE}:      dungeonDef.TopNW,
		{Type: types.TileWall, Mask: mW | mE | mS}: dungeonDef.TopN,
		{Type: types.TileWall, Mask: mS | mW}:      dungeonDef.TopNE,
		{Type: types.TileWall, Mask: mN | mE}:      dungeonDef.TopSW,
		{Type: types.TileWall, Mask: mW | mE | mN}: dungeonDef.TopS,
		{Type: types.TileWall, Mask: mN | mW}:      dungeonDef.TopSE,
		{Type: types.TileWall, Mask: mN | mE | mS}: dungeonDef.TopW,
		{Type: types.TileWall, Mask: mN | mW | mS}: dungeonDef.TopE,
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
	if tile.Type != types.TileWall {
		if tile.Variant > 0.50 {
			return dungeonDef.FloorOne
		}
		if s, ok := BaseTiles[tile.Type]; ok {
			return s
		}
		return dungeonDef.Floor
	}
	// For non-all-4-cardinal walls diagonals are irrelevant; strip them so the
	// key matches the cardinal-only entries in WallTiles. For all-4-cardinal
	// walls keep the full mask so diagonal openings select inner corners.
	cmask := tile.Mask & (types.MaskN | types.MaskE | types.MaskS | types.MaskW)
	lookupMask := cmask
	if cmask == types.MaskN|types.MaskE|types.MaskS|types.MaskW {
		lookupMask = tile.Mask
	}
	if s, ok := WallTiles[types.TileKey{Type: tile.Type, Mask: lookupMask}]; ok {
		return s
	}
	return dungeonDef.Wall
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
