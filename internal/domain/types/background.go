package types

import "fmt"

type BackgroundKey string

const (
	BackgroundUnknown  BackgroundKey = "background.unknown"
	BackgroundAcolyte  BackgroundKey = "background.acolyte"
	BackgroundCriminal BackgroundKey = "background.criminal"
	BackgroundSage     BackgroundKey = "background.sage"
	BackgroundSoldier  BackgroundKey = "background.soldier"
)

// BackgroundKeyFromString returns the declared background key named s
func BackgroundKeyFromString(s string) (BackgroundKey, error) {
	switch value := BackgroundKey(s); value {
	case BackgroundAcolyte,
		BackgroundCriminal,
		BackgroundSage,
		BackgroundSoldier:
		return value, nil
	default:
		return "", fmt.Errorf("unknown background key %q", s)
	}
}
