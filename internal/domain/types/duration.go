package types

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
