package yunxiaofengyin

import "maple/combat"

var data = combat.Gear{
	ID: "1468611", Name: "云啸风吟", Slot: "weapon",
	Levels:      map[int]combat.Stats{15: {AttackBonus: 0.3}},
	ItemElement: "wind", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"超限强度":  {2, 2, 3, 3, 3, 3, 3},
		"累势":    {0, 1, 1, 1, 1, 1, 1},
		"强袭·增伤": {0, 0, 0, 1, 1, 2, 2},
		"贯击·增伤": {0, 0, 0, 0, 2, 2, 4},
	},
}
