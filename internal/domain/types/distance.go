package types

type DistanceFeet int
type DistanceTiles int

const (
	TileSize int = 5
)

func TileToFeet(tiles DistanceTiles) DistanceFeet {
	return DistanceFeet(TileSize * int(tiles))
}

func FeetToTiles(feet DistanceFeet) DistanceTiles {
	return DistanceTiles(int(feet) / TileSize)
}

func ToFeet(distance interface{}) DistanceFeet {
	switch d := distance.(type) {
	case DistanceFeet:
		return DistanceFeet(d)
	case DistanceTiles:
		return TileToFeet(d)
	}
	return 999
}

func ToTiles(distance interface{}) DistanceTiles {
	switch d := distance.(type) {
	case DistanceFeet:
		return FeetToTiles(d)
	case DistanceTiles:
		return d
	}
	return 999
}
