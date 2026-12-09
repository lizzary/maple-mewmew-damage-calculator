package liexi

import "maple/combat"

var data = combat.Gear{
	ID: "1460311", Name: "裂隙", Set: "陷阵勇志", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {AttackBonus: 0.3}},
	ItemElement: "thunder", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"丰体": {2, 2, 2, 3, 3, 3, 3},
		"壁立": {0, 1, 1, 1, 1, 1, 1},
		"坚守": {0, 0, 1, 1, 1, 3, 3},
		"聚能": {0, 0, 0, 0, 1, 1, 2},
	},
}
