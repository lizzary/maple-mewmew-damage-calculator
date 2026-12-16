package xifuliya

import "maple/combat"

const windBreathKey = "xifuliya.breath"

// 一级原生单箭 15/15/22%，三段按 1/2/3 箭闭合总倍率 111%。
var lightArrows = [...]int{1, 2, 3}
var lightPortions = [...]float64{15, 30, 66}

// 西芙莉雅，公测 3217420 的基础成长面板与角色 107001 各级技能描述。
var levels = map[int]combat.Stats{
	1:   {HP: 240, Attack: 50, Defense: 2, Overlimit: 12.672, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 412, Attack: 87, Defense: 11, Overlimit: 31.68, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 607, Attack: 128, Defense: 21, Overlimit: 52.8, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 852, Attack: 179, Defense: 30, Overlimit: 73.92, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1098, Attack: 230, Defense: 40, Overlimit: 105.6, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1487, Attack: 311, Defense: 57, Overlimit: 147.84, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 1876, Attack: 393, Defense: 76, Overlimit: 190.08, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2268, Attack: 475, Defense: 95, Overlimit: 232.32, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2707, Attack: 566, Defense: 114, Overlimit: 295.68, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3150, Attack: 658, Defense: 133, Overlimit: 359.04, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3544, Attack: 740, Defense: 153, Overlimit: 422.4, CritRate: 0.05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":       {111, 122, 133, 144, 155, 167, 178, 189, 200, 211, 222, 233},
	"lumiLight":   {12, 13.2, 14.4, 15.6, 16.8, 18, 19.2, 20.4, 21.6, 22.8, 24, 25.2},
	"heavy":       {48, 52.8, 57.6, 62.4, 67.2, 72, 76.8, 81.6, 86.4, 91.2, 96, 100.8},
	"bloom":       {80, 88, 96, 104, 112, 120, 128, 136, 144, 152, 160, 168},
	"lumiHeavy":   {25, 28, 30, 33, 35, 38, 40, 43, 45, 48, 50, 53},
	"e":           {80, 88, 96, 104, 112, 120, 128, 136, 144, 152, 160, 168},
	"eWind":       {75, 83, 90, 98, 105, 113, 120, 128, 135, 143, 150, 158},
	"lumiE":       {120, 132, 144, 156, 168, 180, 192, 204, 216, 228, 240, 252},
	"q":           {200, 220, 240, 260, 280, 300, 320, 340, 360, 380, 400, 420},
	"entry":       {15, 16.5, 18, 19.5, 21, 22.5, 24, 25.5, 27, 28.5, 30, 31.5},
	"entryGround": {20, 22, 24, 26, 28, 30, 32, 34, 36, 38, 40, 42},
}

// CN_PC_3217420 hero 107001, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 60, 20, 2, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 200, 48, 8, 26, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 340, 68, 14, 58, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 560, 80, 19, 103, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 700, 92, 29, 155, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 900, 108, 36, 213, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1020, 140, 44, 277, 7, 5, 7, 5),
	8:  combat.NewAscension(5, 1200, 164, 53, 341, 9, 5, 7, 7),
	9:  combat.NewAscension(5, 1440, 196, 68, 392, 9, 9, 7, 7),
	10: combat.NewAscension(5, 1720, 240, 83, 411, 9, 9, 9, 11),
	11: combat.NewAscension(5, 2020, 288, 97, 449, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2380, 352, 112, 462, 11, 11, 11, 11),
}

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "嫩芽初露", Description: "西芙莉雅造成的超限伤害提高12%。星鸣技命中敌方时，获得1枚风印记。", Bonuses: []combat.Buff{{OverlimitDamage: .12}}},
		{Name: "枝叶交错", Description: "西芙莉雅普攻期间的移动射击也可叠加「风语」效果。获得「风息」效果时，超限强度提高150点，持续15秒。"},
		{Name: "林间低语", Description: "超限强度提高40点，风属性伤害增幅提高6%。", Overlimit: 40, Bonuses: []combat.Buff{{Element: "wind", ElementalDamage: .06}}},
		{Name: "光隙透影", Description: "西芙莉雅施放星决技消耗风印记时，获得1枚木印记，并额外触发1次范围效果：消耗1枚木印记，造成1次超限伤害。"},
		{Name: "飞叶旋舞", Description: "超限强度提高40点，风属性伤害增幅提高6%。", Overlimit: 40, Bonuses: []combat.Buff{{Element: "wind", ElementalDamage: .06}}},
		{Name: "风语低唱", Description: "西芙莉雅每次重击命中敌方时，超限会心率提高5%，持续20秒，可叠加4层。"},
	},
	Ascensions: ascensions,
	ID:         "xifuliya", Name: "西芙莉雅", Role: "猛攻", Element: "wind", Elements: []string{"wind", "wood"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		"light1":     {EnergyGain: .67, ToughnessRatio: .1666},
		"light2":     {EnergyGain: .3799 * 2, ToughnessRatio: .0958 * 2, Hits: 2},
		"light3":     {EnergyGain: .67 * 3, ToughnessRatio: .1666 * 3, Hits: 3},
		"movingShot": {EnergyGain: 1.2, ToughnessRatio: .3, Action: combat.Light},
		// 露米 107001099/137/138 及绽放 285 没有本体的普通攻击或重击标签。
		"lumiLight": {ToughnessRatio: .1833 * 3, Hits: 3, Untagged: true},
		"lumiHeavy": {ToughnessRatio: .10 * 5, Hits: 5, Untagged: true},
		"lumiE":     {ToughnessRatio: .10 * 5, Hits: 5, Untagged: true},
		"heavy":     {EnergyGain: .6299 * 2, ToughnessRatio: .1583 * 2, Hits: 2},
		"bloom":     {EnergyGain: .6299, ToughnessRatio: .1583, Element: "wood", Untagged: true},
		// 10700142 木段首击可先引爆，风段 188 按五箭全中。
		"eWood": {EnergyGain: .43, ToughnessRatio: .1083, Element: "wood"},
		"eWind": {EnergyGain: .43 * 5, ToughnessRatio: .1083 * 5, Hits: 5},
		"q":     {ToughnessRatio: .1416 * 6, Hits: 6},
		// 入场第 60 帧分三轨发射 1+3+1 支箭，按每支均命中木桩且落地范围覆盖木桩估算上限。
		"entry": {EnergyGain: .3499 * entryArrows * 2, ToughnessRatio: .0883 * entryArrows * 2, Hits: entryArrows * 2},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
