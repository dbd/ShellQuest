package rand

func Hash(seed uint64, parts ...uint64) uint64 {
	h := seed + 0x9e3779b97f4a7c15
	for _, i := range parts {
		z := h ^ i + 0x9e3779b97f4a7c15
		z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
		z = (z ^ z>>27) * 0x94d049bb133111eb
		z = z ^ z>>31
		h += z
	}
	return h
}
