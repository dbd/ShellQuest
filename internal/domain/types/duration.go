package types

import "fmt"

type Duration int
type Tick int

const (
	DurationInvalid Duration = iota
	DurationInstaneous
	DurationOneMinute
	DurationTenMinute
	DurationOneHour
	DurationTwentyFourHour
	DurationIndefinite
)

func (d Duration) String() string {
	switch d {
	case DurationInstaneous:
		return "Instaneous"
	case DurationOneMinute:
		return "1 Minute"
	case DurationTenMinute:
		return "10 Minutes"
	case DurationOneHour:
		return "1 Hour"
	case DurationTwentyFourHour:
		return "24 Hours"
	default:
		return "Unknown"
	}
}

func (d Duration) Ticks() Tick {
	switch d {
	case DurationInstaneous:
		return 0
	case DurationOneMinute:
		return 10
	case DurationTenMinute:
		return 100
	case DurationOneHour:
		return 600
	case DurationTwentyFourHour:
		return 14400
	default:
		return 0
	}
}

// ToString returns the stable name used in content and saves
func (d Duration) ToString() string {
	switch d {
	case DurationInvalid:
		return "none"
	case DurationInstaneous:
		return "instantaneous"
	case DurationOneMinute:
		return "one_minute"
	case DurationTenMinute:
		return "ten_minutes"
	case DurationOneHour:
		return "one_hour"
	case DurationTwentyFourHour:
		return "twenty_four_hours"
	case DurationIndefinite:
		return "indefinite"
	default:
		return "unknown"
	}
}

func DurationFromString(s string) (Duration, error) {
	switch s {
	case "none":
		return DurationInvalid, nil
	case "instantaneous":
		return DurationInstaneous, nil
	case "one_minute":
		return DurationOneMinute, nil
	case "ten_minutes":
		return DurationTenMinute, nil
	case "one_hour":
		return DurationOneHour, nil
	case "twenty_four_hours":
		return DurationTwentyFourHour, nil
	case "indefinite":
		return DurationIndefinite, nil
	default:
		return DurationInvalid, fmt.Errorf("unknown duration %q", s)
	}
}

func (d Duration) MarshalText() ([]byte, error) {
	return []byte(d.ToString()), nil
}

func (d *Duration) UnmarshalText(text []byte) error {
	duration, err := DurationFromString(string(text))
	if err != nil {
		return err
	}
	*d = duration
	return nil
}
