package lingkong

import "maple/combat"

var data = combat.Gear{
	ID: "1469611", Name: "凌空", Slot: "weapon",
	Levels:      map[int]combat.Stats{15: {AttackBonus: 0.3}},
	ItemElement: "ice", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"劲贯":    {2, 2, 3, 3, 3, 4, 4},
		"星移·劲贯": {0, 1, 1, 2, 2, 2, 3},
		"锐守":    {0, 0, 0, 0, 2, 2, 2},
	},
}
