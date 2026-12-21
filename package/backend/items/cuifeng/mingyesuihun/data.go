package mingyesuihun

import "maple/combat"

var data = combat.Gear{
	ID: "1463611", Name: "冥夜碎魂", Set: "摧锋", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {BreakPower: 180}},
	ItemElement: "dark", ItemElementBonus: .36,
	// accessory.subAttr 指向 1463711，与落雷的裁决交叉引用。
	ItemAffixes: map[string][7]int{
		"猛击":    {2, 2, 2, 2, 2, 2, 2},
		"累势":    {0, 1, 1, 1, 3, 3, 3},
		"劲贯":    {0, 0, 1, 1, 1, 2, 2},
		"强袭·增伤": {0, 0, 0, 1, 1, 1, 2},
	},
}
