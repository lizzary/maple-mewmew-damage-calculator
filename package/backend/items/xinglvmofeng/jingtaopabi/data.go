package jingtaopabi

import "maple/combat"

var data = combat.Gear{
	ID: "1467511", Name: "惊涛拍壁", Set: "行旅磨锋", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {HPBonus: .35}},
	ItemElement: "water", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"生息": {2, 2, 2, 3, 3, 3, 3},
		"壁立": {0, 1, 1, 1, 3, 3, 3},
		"丰体": {0, 0, 1, 1, 1, 3, 3},
		"坚守": {0, 0, 0, 0, 0, 0, 3},
	},
}
