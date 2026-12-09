package cuizhixi

import "maple/combat"

var data = combat.Gear{
	ID: "1466911", Name: "翠之息", Set: "复奏之章", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {HPBonus: 0.35}},
	ItemElement: "wood", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"生息": {2, 2, 2, 2, 2, 4, 4},
		"丰体": {0, 1, 2, 2, 2, 2, 2},
		"聚能": {0, 0, 0, 1, 1, 1, 2},
		"壁立": {0, 0, 0, 0, 2, 2, 2},
	},
}
