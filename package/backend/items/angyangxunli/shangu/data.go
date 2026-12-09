package shangu

import "maple/combat"

var data = combat.Gear{
	ID: "1463011", Name: "山骨", Set: "昂扬巡礼", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: .30}},
	ItemElement: "earth", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"丰体":   {2, 2, 2, 3, 3, 3, 3},
		"劲贯伤害": {0, 1, 1, 1, 1, 3, 5},
		"绝地":   {0, 0, 1, 1, 3, 3, 3},
	},
}
