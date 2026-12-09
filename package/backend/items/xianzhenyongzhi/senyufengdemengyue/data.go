package senyufengdemengyue

import "maple/combat"

var data = combat.Gear{
	ID: "1465411", Name: "森与风的盟约", Set: "陷阵勇志", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {AttackBonus: 0.3}},
	ItemElement: "wind", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"丰体": {2, 2, 2, 2, 2, 4, 4},
		"壁立": {0, 1, 1, 1, 1, 1, 1},
		"坚守": {0, 0, 1, 3, 3, 3, 3},
		"猛击": {0, 0, 0, 0, 2, 2, 4},
	},
}
