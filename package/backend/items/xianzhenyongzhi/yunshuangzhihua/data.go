package yunshuangzhihua

import "maple/combat"

var data = combat.Gear{
	ID: "1465111", Name: "陨霜之花", Set: "陷阵勇志", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {AttackBonus: 0.3}},
	ItemElement: "ice", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"壁立": {2, 2, 2, 2, 2, 2, 2},
		"坚守": {0, 1, 1, 2, 2, 2, 4},
		"丰体": {0, 0, 1, 1, 1, 2, 2},
		"猛击": {0, 0, 0, 0, 2, 2, 2},
	},
}
