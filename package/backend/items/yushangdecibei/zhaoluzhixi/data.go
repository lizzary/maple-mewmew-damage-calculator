package zhaoluzhixi

import "maple/combat"

var data = combat.Gear{
	ID: "1466011", Name: "朝露之嬉", Set: "愈伤的慈悲", Slot: "lower",
	Levels: map[int]combat.Stats{15: {Defense: 148}},
	ItemAffixes: map[string][7]int{
		"壁立": {2, 2, 2, 2, 2, 2, 2},
		"累势": {0, 1, 1, 1, 1, 1, 1},
		"丰体": {0, 0, 1, 1, 3, 3, 3},
		"聚能": {0, 0, 0, 1, 1, 3, 3},
		"雄发": {0, 0, 0, 0, 0, 0, 2},
	},
}
