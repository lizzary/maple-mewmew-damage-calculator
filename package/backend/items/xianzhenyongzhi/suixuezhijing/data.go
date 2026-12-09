package suixuezhijing

import "maple/combat"

var data = combat.Gear{
	ID: "1465511", Name: "碎雪之晶", Set: "陷阵勇志", Slot: "ring",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: 0.3}},
	ItemElement: "ice", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"坚守": {2, 2, 2, 2, 2, 2, 2},
		"猛击": {0, 1, 1, 2, 2, 2, 2},
		"聚能": {0, 0, 1, 1, 1, 1, 3},
		"累势": {0, 0, 0, 0, 2, 4, 4},
	},
}
