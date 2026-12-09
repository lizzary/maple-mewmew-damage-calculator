package shuguangzhuilin

import "maple/combat"

var data = combat.Gear{
	ID: "1461911", Name: "曙光坠临", Set: "藏锋破势", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {AttackBonus: .30}},
	ItemElement: "light", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"坚守":   {2, 2, 2, 2, 2, 2, 2},
		"劲贯伤害": {0, 1, 1, 2, 2, 4, 6},
		"锐守":   {0, 0, 1, 1, 2, 2, 2},
	},
}
