# Sprite Sheet Struct Refactor

## Context

The current `DungeonSheet` struct is a flat bag of 16 named sprites. Tile selection uses `BaseTiles` and `WallTiles` maps keyed on `types.TileKey`, which causes key collisions: ceiling-interior tiles and wall-face-top tiles share the same 8-bit cardinal mask in some configurations, so the map cannot distinguish them. The fix replaces the flat struct and maps with typed grouped structs (`Terrain`, `FloorSprites`, `CeilingSprites`, `WallSprites`) and rewrites `baseTileForPos` to use direct field access plus a south-neighbor look-ahead to detect the face-top row.

---

### 1. New types — `internal/ui/ebit/sprites.go`

Replace `DungeonSheet` with:

```go
// Variant pairs a sprite with a probability range within [0,1).
// tile.Variant (a per-tile hash) is checked against Min/Max to select it.
type Variant struct {
    Sprite Sprite
    Min    float32
    Max    float32
}

// FloorSprites holds a default tile and optional visual variants.
// Variants are checked in order; Default is used when none match.
type FloorSprites struct {
    Default  Sprite
    Variants []Variant
}

// CeilingSprites covers all 9 directional ceiling tiles and 4 inner corners.
// SW/S/SE double as the wall face-top row (same sheet coordinates).
type CeilingSprites struct {
    NW, N, NE Sprite
    W,  C,  E Sprite
    SW, S,  SE Sprite
    INW, INE   Sprite
    ISW, ISE   Sprite
}

// WallSprites holds the visible wall face body sprite.
// The face-top row reuses CeilingSprites.SW/S/SE (same sheet coordinates).
type WallSprites struct {
    Face Sprite
}

// Terrain groups all tile sprites for one dungeon theme.
type Terrain struct {
    Floor   FloorSprites
    Ceiling CeilingSprites
    Wall    WallSprites
}
```

Replace `var dungeonDef = DungeonSheet{...}` with `var dungeonTerrain = Terrain{...}`.
Coordinates are unchanged — just reorganised:

```go
var dungeonTerrain = Terrain{
    Floor: FloorSprites{
        Default:  Sprite{X: 0, Y: 0, W: 16, H: 16},
        Variants: []Variant{
            {Sprite: Sprite{X: 16, Y: 0, W: 16, H: 16}, Min: 0.85, Max: 1.0},
        },
    },
    Ceiling: CeilingSprites{
        NW:  Sprite{X: 0,  Y: 16, W: 16, H: 16},
        N:   Sprite{X: 16, Y: 16, W: 16, H: 16},
        NE:  Sprite{X: 32, Y: 16, W: 16, H: 16},
        W:   Sprite{X: 0,  Y: 32, W: 16, H: 16},
        C:   Sprite{X: 16, Y: 32, W: 16, H: 16},
        E:   Sprite{X: 32, Y: 32, W: 16, H: 16},
        SW:  Sprite{X: 0,  Y: 48, W: 16, H: 16},
        S:   Sprite{X: 16, Y: 48, W: 16, H: 16},
        SE:  Sprite{X: 32, Y: 48, W: 16, H: 16},
        ISE: Sprite{X: 0,  Y: 64, W: 16, H: 16},
        ISW: Sprite{X: 16, Y: 64, W: 16, H: 16},
        INE: Sprite{X: 0,  Y: 80, W: 16, H: 16},
        INW: Sprite{X: 16, Y: 80, W: 16, H: 16},
    },
    Wall: WallSprites{
        Face: Sprite{X: 32, Y: 0, W: 16, H: 16},
    },
}
```

Delete `DungeonSheet` struct.

---

### 2. Rewrite `baseTileForPos` — `internal/ui/ebit/tiles.go`

Delete `BaseTiles`, `WallTiles`, and the `mN/mE/mS/mW/mNE/mNW/mSE/mSW` shorthand vars.

The five code paths must be checked in this order (face-top before all-4-cardinal, because a center face-top tile can have all 4 cardinal bits set):

```go
func baseTileForPos(ctx RenderCtx, pos types.Pos) Sprite {
    tile := ctx.frame.Map.World.Tiles[pos]
    t := dungeonTerrain

    // Non-wall
    if tile.Type != types.TileWall {
        for _, v := range t.Floor.Variants {
            if tile.Variant >= v.Min && tile.Variant < v.Max {
                return v.Sprite
            }
        }
        return t.Floor.Default
    }

    cmask := tile.Mask & (types.MaskN | types.MaskE | types.MaskS | types.MaskW)

    // Face-body: south is floor
    if cmask&types.MaskS == 0 {
        return t.Wall.Face
    }

    // Face-top: south neighbor's south is floor
    south := ctx.frame.Map.World.Tiles[types.Pos{X: pos.X, Y: pos.Y + 1}]
    southMask := south.Mask & (types.MaskN | types.MaskE | types.MaskS | types.MaskW)
    if southMask&types.MaskS == 0 {
        return faceTopSprite(t.Ceiling, cmask)
    }

    // Inner corners: all 4 cardinals set
    if cmask == types.MaskN|types.MaskE|types.MaskS|types.MaskW {
        diag := tile.Mask &^ cmask
        switch {
        case diag&types.MaskSE == 0: return t.Ceiling.ISE
        case diag&types.MaskSW == 0: return t.Ceiling.ISW
        case diag&types.MaskNE == 0: return t.Ceiling.INE
        case diag&types.MaskNW == 0: return t.Ceiling.INW
        default:                     return t.Ceiling.C
        }
    }

    // Ceiling row
    return ceilingSprite(t.Ceiling, cmask)
}

// faceTopSprite selects SW/S/SE from the ceiling sprites based on E/W neighbours.
func faceTopSprite(c CeilingSprites, cmask int) Sprite {
    hasE := cmask&types.MaskE != 0
    hasW := cmask&types.MaskW != 0
    switch {
    case hasE && !hasW: return c.SW
    case !hasE && hasW: return c.SE
    default:            return c.S
    }
}

// ceilingSprite maps the cardinal mask to the correct ceiling sprite.
func ceilingSprite(c CeilingSprites, cmask int) Sprite {
    hasN := cmask&types.MaskN != 0
    hasE := cmask&types.MaskE != 0
    hasW := cmask&types.MaskW != 0
    switch {
    case !hasN && hasE && !hasW: return c.NW
    case !hasN && hasE && hasW:  return c.N
    case !hasN && !hasE && hasW: return c.NE
    case hasN && hasE && !hasW:  return c.W
    case hasN && !hasE && hasW:  return c.E
    default:                     return c.C
    }
}
```

---

### 3. Floor variant selection — `internal/ui/ebit/mapview.go`

No change needed — the variant logic is now inside `baseTileForPos`.

---

## Files to Modify

| File | Action |
|---|---|
| `internal/ui/ebit/sprites.go` | Add `FloorSprites`, `CeilingSprites`, `WallSprites`, `Terrain`; replace `dungeonDef DungeonSheet` with `dungeonTerrain Terrain`; delete `DungeonSheet` |
| `internal/ui/ebit/tiles.go` | Delete `BaseTiles`, `WallTiles`, mask shorthand vars; rewrite `baseTileForPos`; add `faceTopSprite`, `ceilingSprite` helpers |

---

## Verification

```bash
go build ./internal/ui/ebit/...
```

Manual with `debugMask = true`:
- Ceiling interior left-edge tiles beside a vertical wall show `W` sprite, not a face-top sprite
- Face-top row (tile directly above `Wall.Face`) shows `SW`/`S`/`SE` based on neighbours
- Face-body row (southernmost wall tile before floor) shows `Wall.Face`
- Inner corner tiles render correctly at concave corners
