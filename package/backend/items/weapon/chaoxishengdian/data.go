package chaoxishengdian

import "maple/combat"

var data = combat.Gear{
	ID: "1469211", Name: "潮汐圣典", Slot: "weapon",
	Levels:      map[int]combat.Stats{15: {EnergyRecharge: 0.3}},
	ItemElement: "water", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"丰体": {2, 2, 2, 2, 2, 2, 2},
		"累势": {0, 1, 1, 1, 1, 3, 3},
		"坚守": {0, 0, 1, 3, 3, 3, 3},
		"雄发": {0, 0, 0, 0, 2, 2, 4},
	},
}
