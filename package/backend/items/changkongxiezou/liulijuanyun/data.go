package liulijuanyun

import "maple/combat"

var data = combat.Gear{
	ID: "1460811", Name: "琉璃卷云", Set: "长空协奏", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {Overlimit: 320}},
	ItemElement: "wind", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"生息":    {2, 2, 3, 3, 3, 3, 3},
		"超限强度":  {0, 1, 1, 2, 2, 3, 3},
		"超限·重锋": {0, 0, 0, 0, 1, 1, 2},
	},
}
