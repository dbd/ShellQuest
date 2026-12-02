package types

import "fmt"

// Pos represents a position on a 2D grid
type Pos struct {
	X int
	Y int
}

type ActorPos struct {
	ActorID ActorID
	Pos     Pos
}

// Add returns a new position offset by the given position
func (p Pos) Add(offset Pos) Pos {
	return Pos{X: p.X + offset.X, Y: p.Y + offset.Y}
}

// AddXY returns a new position offset by dx, dy (legacy compatibility)
func (p Pos) AddXY(dx, dy int) Pos {
	return Pos{X: p.X + dx, Y: p.Y + dy}
}

// Adjacent8 returns all 8 adjacent positions (including diagonals)
func (p Pos) Adjacent8() []Pos {
	return []Pos{
		{p.X - 1, p.Y - 1}, {p.X, p.Y - 1}, {p.X + 1, p.Y - 1},
		{p.X - 1, p.Y}, {p.X + 1, p.Y},
		{p.X - 1, p.Y + 1}, {p.X, p.Y + 1}, {p.X + 1, p.Y + 1},
	}
}

// Adjacent4 returns the 4 cardinal adjacent positions (no diagonals)
func (p Pos) Adjacent4() []Pos {
	return []Pos{
		{p.X, p.Y - 1}, // North
		{p.X + 1, p.Y}, // East
		{p.X, p.Y + 1}, // South
		{p.X - 1, p.Y}, // West
	}
}

// Equals returns true if positions are equal
func (p Pos) Equals(other Pos) bool {
	return p.X == other.X && p.Y == other.Y
}

func (p Pos) IsAdjacent8(q Pos) bool {
	dx := p.X - q.X
	if dx < 0 {
		dx = -dx
	}
	dy := p.Y - q.Y
	if dy < 0 {
		dy = -dy
	}
	return (dx <= 1 && dy <= 1) && (dx != 0 || dy != 0)
}
func (p Pos) Path(to Pos) []Pos {
	var path []Pos
	x := p.X
	y := p.Y
	dx := to.X - p.X
	sx := 1
	if dx < 0 {
		dx = -dx
		sx = -1
	}
	dy := to.Y - p.Y
	sy := 1
	if dy < 0 {
		dy = -dy
		sy = -1
	}
	pi := dx - dy
	for i := 0; true; i++ {
		if x == to.X && y == to.Y {
			break
		}
		if i != 0 {
			// skip the first cell and the last cell since we
			// break before we hit this
			path = append(path, Pos{X: x, Y: y})
		}
		p1 := 2 * pi
		if p1 > -dy {
			pi -= dy
			x += sx
		}
		if p1 < dx {
			pi += dx
			y += sy

		}
	}
	return path
}

type AreaShape int

const (
	AreaNone AreaShape = iota
	AreaSphere
	AreaCone
	AreaCube
	AreaLine
	AreaCylinder
)

type AreaSpec struct {
	Shape        AreaShape
	CasterOrigin bool
	Radius       DistanceTiles
	Length       DistanceTiles
	Width        DistanceTiles
	Height       DistanceTiles
}

type MoveDirection int

const (
	MoveAway MoveDirection = iota
	MoveToward
	MoveTo
)

// ToString returns the stable name used in content and saves
func (s AreaShape) ToString() string {
	switch s {
	case AreaNone:
		return "none"
	case AreaSphere:
		return "sphere"
	case AreaCone:
		return "cone"
	case AreaCube:
		return "cube"
	case AreaLine:
		return "line"
	case AreaCylinder:
		return "cylinder"
	default:
		return "unknown"
	}
}

func AreaShapeFromString(s string) (AreaShape, error) {
	switch s {
	case "none":
		return AreaNone, nil
	case "sphere":
		return AreaSphere, nil
	case "cone":
		return AreaCone, nil
	case "cube":
		return AreaCube, nil
	case "line":
		return AreaLine, nil
	case "cylinder":
		return AreaCylinder, nil
	default:
		return AreaNone, fmt.Errorf("unknown area shape %q", s)
	}
}

func (s AreaShape) MarshalText() ([]byte, error) {
	return []byte(s.ToString()), nil
}

func (s *AreaShape) UnmarshalText(text []byte) error {
	shape, err := AreaShapeFromString(string(text))
	if err != nil {
		return err
	}
	*s = shape
	return nil
}

// ToString returns the stable name used in content and saves
func (d MoveDirection) ToString() string {
	switch d {
	case MoveAway:
		return "away"
	case MoveToward:
		return "toward"
	case MoveTo:
		return "to"
	default:
		return "unknown"
	}
}

func MoveDirectionFromString(s string) (MoveDirection, error) {
	switch s {
	case "away":
		return MoveAway, nil
	case "toward":
		return MoveToward, nil
	case "to":
		return MoveTo, nil
	default:
		return 0, fmt.Errorf("unknown move direction %q", s)
	}
}

func (d MoveDirection) MarshalText() ([]byte, error) {
	return []byte(d.ToString()), nil
}

func (d *MoveDirection) UnmarshalText(text []byte) error {
	direction, err := MoveDirectionFromString(string(text))
	if err != nil {
		return err
	}
	*d = direction
	return nil
}
