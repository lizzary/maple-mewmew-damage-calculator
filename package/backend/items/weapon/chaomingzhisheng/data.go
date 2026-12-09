package chaomingzhisheng

import "maple/combat"

var data = combat.Gear{
	ID: "1468311", Name: "潮鸣之声", Slot: "weapon",
	Levels:      map[int]combat.Stats{15: {AttackBonus: 0.3}},
	ItemElement: "water", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"生息": {2, 2, 2, 3, 3, 4, 4},
		"殊死": {0, 1, 1, 1, 1, 1, 3},
		"绝地": {0, 0, 1, 1, 3, 3, 3},
	},
}
