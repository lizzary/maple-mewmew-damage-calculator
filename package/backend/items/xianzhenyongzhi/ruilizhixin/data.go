package ruilizhixin

import "maple/combat"

var data = combat.Gear{
	ID: "1469411", Name: "锐利之心", Set: "陷阵勇志", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {AttackBonus: 0.3}},
	ItemElement: "none", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"壁立": {2, 2, 2, 2, 2, 2, 2},
		"坚守": {0, 1, 1, 2, 2, 2, 4},
		"丰体": {0, 0, 1, 1, 1, 2, 2},
		"猛击": {0, 0, 0, 0, 2, 2, 2},
	},
}
