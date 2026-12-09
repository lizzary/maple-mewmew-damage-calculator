package chenxingjiangsheng

import "maple/combat"

var data = combat.Gear{
	ID: "1462211", Name: "晨星将升", Set: "藏锋破势", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {CritDamage: .29}},
	ItemElement: "light", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"丰体":    {2, 2, 2, 2, 2, 2, 2},
		"劲贯":    {0, 1, 1, 2, 4, 6, 6},
		"星移·劲贯": {0, 0, 1, 1, 1, 1, 3},
	},
}
