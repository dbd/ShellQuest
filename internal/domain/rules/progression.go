package rules

// xpThresholds maps total character level to the minimum XP required to reach it.
// Index = level (1-based). SRD Character Advancement table.
var xpThresholds = [21]int{
	0,      // unused (index 0)
	0,      // level 1
	300,    // level 2
	900,    // level 3
	2700,   // level 4
	6500,   // level 5
	14000,  // level 6
	23000,  // level 7
	34000,  // level 8
	48000,  // level 9
	64000,  // level 10
	85000,  // level 11
	100000, // level 12
	120000, // level 13
	140000, // level 14
	165000, // level 15
	195000, // level 16
	225000, // level 17
	265000, // level 18
	305000, // level 19
	355000, // level 20
}

// LevelForXP returns the total character level for a given XP total.
func LevelForXP(xp int) int {
	level := 1
	for l := 2; l <= 20; l++ {
		if xp >= xpThresholds[l] {
			level = l
		} else {
			break
		}
	}
	return level
}

// xpByCR maps CR (as a string key) to XP award. SRD Monster XP table.
// Fractional CRs: 0=0, 1/8=25, 1/4=50, 1/2=100.
var xpByCR = map[float64]int{
	0:     10,
	0.125: 25,
	0.25:  50,
	0.5:   100,
	1:     200,
	2:     450,
	3:     700,
	4:     1100,
	5:     1800,
	6:     2300,
	7:     2900,
	8:     3900,
	9:     5000,
	10:    5900,
	11:    7200,
	12:    8400,
	13:    10000,
	14:    11500,
	15:    13000,
	16:    15000,
	17:    18000,
	18:    20000,
	19:    22000,
	20:    25000,
	21:    33000,
	22:    41000,
	23:    50000,
	24:    62000,
	30:    155000,
}

// XPForCR returns the XP award for a creature of the given Challenge Rating.
func XPForCR(cr float64) int {
	return xpByCR[cr]
}
