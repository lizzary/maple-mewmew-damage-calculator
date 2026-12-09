package xiaer

import "maple/combat"

// 公测 3217420：hero-loadout 的基础面板，角色 109002 的各级技能与命中资源表。
var levels = map[int]combat.Stats{
	1:   {HP: 259, Attack: 59, Defense: 3, Overlimit: 5.7, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 444, Attack: 102, Defense: 12, Overlimit: 14.25, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 655, Attack: 149, Defense: 23, Overlimit: 23.75, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 919, Attack: 209, Defense: 34, Overlimit: 33.25, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1184, Attack: 268, Defense: 45, Overlimit: 47.5, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1604, Attack: 363, Defense: 64, Overlimit: 66.5, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 2023, Attack: 458, Defense: 86, Overlimit: 85.5, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2445, Attack: 553, Defense: 107, Overlimit: 104.5, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2919, Attack: 660, Defense: 129, Overlimit: 133, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3397, Attack: 767, Defense: 151, Overlimit: 161.5, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3821, Attack: 862, Defense: 172, Overlimit: 190, CritRate: 0.05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light": {441, 485, 529, 573, 617, 662, 706, 750, 794, 838, 882, 926},
	"heavy": {50, 55, 60, 65, 70, 75, 80, 85, 90, 95, 100, 105},
	"spear": {350, 385, 420, 455, 490, 525, 560, 595, 630, 665, 700, 735},
	"e":     {460, 506, 552, 598, 644, 690, 736, 782, 828, 874, 920, 966},
	"q":     {1540, 1588, 1733, 1877, 2022, 2166, 2310, 2455, 2599, 2744, 2888, 3032},
	"entry": {260, 286, 312, 338, 364, 390, 416, 442, 468, 494, 520, 546},
}

// CN_PC_3217420 hero 109002, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 60, 20, 2, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 200, 64, 8, 0, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 380, 100, 13, 0, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 560, 140, 20, 0, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 720, 184, 29, 0, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 940, 236, 35, 0, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1080, 296, 45, 0, 7, 5, 7, 5),
	8:  combat.NewAscension(5, 1300, 356, 53, 0, 9, 5, 7, 7),
	9:  combat.NewAscension(5, 1540, 416, 69, 0, 9, 9, 7, 7),
	10: combat.NewAscension(5, 1840, 464, 85, 0, 11, 9, 9, 9),
	11: combat.NewAscension(5, 2120, 532, 101, 0, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2480, 600, 117, 0, 11, 11, 11, 11),
}

var Definition = combat.Character{
	Ascensions: ascensions,
	ID:         "xiaer", Name: "夏儿", Role: "爆发", Element: "water", Elements: []string{"water", "light"},
	Levels: levels, Skills: skills, BreakPower: 560,
	Resources: map[string]combat.Resource{
		"light": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
		"heavy": {EnergyGain: 6.1, ToughnessRatio: 1.516},
		"spear": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
		"e":     {EnergyGain: 2.8589, ToughnessRatio: 0.7161},
		"q":     {EnergyGain: 0, ToughnessRatio: 1.8997},
		"entry": {EnergyGain: 5.16, ToughnessRatio: 1.2828},
	},
	New: func(b combat.Build) combat.Card { return &card{skillLevels: ascensions[b.Ascension].SkillLevels} },
}
