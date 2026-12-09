package bianzhiying

import "maple/combat"

var data = combat.Gear{
	ID: "1462011", Name: "彼岸之影", Set: "藏锋破势", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {AttackBonus: .30}},
	ItemElement: "dark", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"丰体":    {2, 2, 2, 2, 2, 2, 2},
		"劲贯伤害":  {0, 1, 1, 2, 2, 4, 6},
		"锐守":    {0, 0, 1, 1, 1, 1, 1},
		"劲贯·累势": {0, 0, 0, 0, 1, 1, 1},
	},
}
