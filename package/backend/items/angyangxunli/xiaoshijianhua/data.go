package xiaoshijianhua

import "maple/combat"

var data = combat.Gear{
	ID: "1462811", Name: "宵时见花", Set: "昂扬巡礼", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {CritDamage: .29}},
	ItemElement: "dark", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"劲贯":    {2, 2, 2, 2, 2, 2, 2},
		"锐守":    {0, 1, 1, 2, 2, 3, 3},
		"贯击·增伤": {0, 0, 1, 1, 2, 2, 3},
	},
}
