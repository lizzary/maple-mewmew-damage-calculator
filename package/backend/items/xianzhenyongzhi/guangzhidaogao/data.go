package guangzhidaogao

import "maple/combat"

var data = combat.Gear{
	ID: "1465711", Name: "光之祷告", Set: "陷阵勇志", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: 0.3}},
	ItemElement: "light", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"累势":    {2, 2, 2, 2, 4, 4, 4},
		"坚守":    {0, 2, 2, 3, 3, 3, 3},
		"贯击·增伤": {0, 0, 1, 1, 1, 2, 4},
	},
}
