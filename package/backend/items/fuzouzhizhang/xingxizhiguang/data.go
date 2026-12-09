package xingxizhiguang

import "maple/combat"

var data = combat.Gear{
	ID: "1466811", Name: "星息之光", Set: "复奏之章", Slot: "lower",
	Levels: map[int]combat.Stats{15: {Defense: 148}},
	ItemAffixes: map[string][7]int{
		"累势": {2, 3, 3, 3, 3, 3, 3},
		"生息": {0, 0, 1, 1, 3, 3, 3},
		"聚能": {0, 0, 0, 1, 1, 1, 3},
		"坚守": {0, 0, 0, 0, 0, 3, 3},
	},
}
