package types

type ActorIDValue struct {
	Key   ActorID
	Value int
}

type Range struct {
	Min int
	Max int
}

func (r Range) Contains(i int) bool {
	if r.Min == 0 && r.Max == 0 {
		return true
	}
	return r.Min < i && i <= r.Max
}
