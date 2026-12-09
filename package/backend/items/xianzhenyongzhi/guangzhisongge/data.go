package guangzhisongge

import "maple/combat"

var data = combat.Gear{
	ID: "1465311", Name: "光之颂歌", Set: "陷阵勇志", Slot: "earring",
	Levels:      map[int]combat.Stats{15: {AttackBonus: 0.3}},
	ItemElement: "light", ItemElementBonus: .36,
	ItemAffixes: map[string][7]int{
		"坚守":    {2, 2, 2, 3, 3, 3, 3},
		"壁立":    {0, 1, 1, 1, 1, 1, 1},
		"贯击·增伤": {0, 0, 1, 1, 1, 2, 2},
		"聚能":    {0, 0, 0, 0, 1, 1, 3},
	},
}
