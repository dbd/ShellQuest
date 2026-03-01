package types

type FactionID string

const (
	FactionAdventurers FactionID = "adventurers"
	FactionGoblins     FactionID = "goblins"
	FactionGuards      FactionID = "guards"
	FactionBandit      FactionID = "bandit"
	FactionNeutral     FactionID = "neutral"
)

type Allegiance struct {
	Primary FactionID
	Tags    map[string]struct{} // optional: "undead", "beast", "civilian"
}
