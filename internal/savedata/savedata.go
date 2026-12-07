package savedata

const CurrentVersion = 1

type IDCounters struct {
	Actor           uint64 `json:"actor"`
	FeatureInstance uint64 `json:"feature_instance"`
	ClassInstance   uint64 `json:"class_instance"`
	Spell           uint64 `json:"spell"`
	ItemInstance    uint64 `json:"item_instance"`
	Area            uint64 `json:"area"`
}

type ActorEntry struct {
	ID     uint64         `json:"id"`
	Params map[string]any `json:"params"`
}

type PosEntry struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type ActorPosEntry struct {
	ActorID uint64   `json:"actor_id"`
	Pos     PosEntry `json:"pos"`
}

type OccupantEntry struct {
	Pos     PosEntry `json:"pos"`
	ActorID uint64   `json:"actor_id"`
}

type WorldSpecDTO struct {
	Width      int             `json:"width"`
	Height     int             `json:"height"`
	FillRatio  int             `json:"fill_ratio"`
	Iterations int             `json:"iterations"`
	Algo       string          `json:"algo"`
	Seed       uint64          `json:"seed"`
	ActorPos   []ActorPosEntry `json:"actor_pos"`
	Occupant   []OccupantEntry `json:"occupant"`
}

type SaveFile struct {
	Version    int            `json:"version"`
	Game       map[string]any `json:"game"`
	IDCounters IDCounters     `json:"id_counters"`
	Actors     []ActorEntry   `json:"actors"`
	World      WorldSpecDTO   `json:"world"`
}
