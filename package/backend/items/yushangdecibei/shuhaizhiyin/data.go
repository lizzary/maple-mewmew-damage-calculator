package shuhaizhiyin

import "maple/combat"

var data = combat.Gear{
	ID: "1465911", Name: "树海之荫", Set: "愈伤的慈悲", Slot: "upper",
	Levels: map[int]combat.Stats{15: {HP: 3150}},
	ItemAffixes: map[string][7]int{
		"生息": {2, 2, 3, 3, 3, 3, 3},
		"壁立": {0, 1, 1, 2, 2, 3, 3},
		"雄发": {0, 0, 0, 0, 1, 1, 2},
	},
}
