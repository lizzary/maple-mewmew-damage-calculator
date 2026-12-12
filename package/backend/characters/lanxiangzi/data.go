package lanxiangzi

import "maple/combat"

// 公测客户端 3217420 的基础等级面板，未叠加临阶。百分比技能表按游戏等级从 1 开始。
var levels = map[int]combat.Stats{
	1:   {HP: 254, Attack: 57, Defense: 3, Overlimit: 8.652, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 437, Attack: 97, Defense: 12, Overlimit: 21.63, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 643, Attack: 142, Defense: 23, Overlimit: 36.05, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 903, Attack: 199, Defense: 33, Overlimit: 50.47, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1163, Attack: 255, Defense: 43, Overlimit: 72.1, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1575, Attack: 346, Defense: 62, Overlimit: 100.94, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 1987, Attack: 436, Defense: 83, Overlimit: 129.78, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2401, Attack: 527, Defense: 104, Overlimit: 158.62, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2866, Attack: 628, Defense: 124, Overlimit: 201.88, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3335, Attack: 730, Defense: 145, Overlimit: 245.14, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3752, Attack: 821, Defense: 166, Overlimit: 288.4, CritRate: 0.05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":       {209, 230, 251, 272, 293, 314, 334, 355, 376, 397, 418, 439},
	"heavy":       {60, 66, 72, 78, 84, 90, 96, 102, 108, 114, 120, 126},
	"e":           {135, 149, 162, 176, 189, 203, 216, 230, 243, 257, 270, 284},
	"coffin1":     {18, 20, 22, 23, 25, 27, 29, 31, 32, 34, 36, 38},
	"coffin2":     {36, 40, 43, 47, 50, 54, 58, 61, 65, 68, 72, 76},
	"coffin3":     {81, 89, 97, 105, 113, 122, 130, 138, 146, 154, 162, 170},
	"shock":       {20, 22, 24, 26, 28, 30, 32, 34, 36, 38, 40, 42},
	"summonShock": {150, 165, 180, 195, 210, 225, 240, 255, 270, 285, 300, 315},
	"q":           {164, 180, 197, 213, 230, 246, 262, 279, 295, 312, 328, 344},
	// 101014142：按星决等级取战斗覆盖值，保留半个百分点。
	"qBonus": {15, 16.5, 18, 19.5, 21, 22.5, 24, 25.5, 27, 28.5, 30, 31.5},
	"qIce":   {150, 165, 180, 195, 210, 225, 240, 255, 270, 285, 300, 315},
	"exit":   {81, 89, 97, 105, 113, 122, 130, 138, 146, 154, 162, 170},
	"light1": {15, 16.5, 18, 19.5, 21, 22.5, 24, 25.5, 27, 28.5, 30, 31.5},
	"light2": {35, 38.5, 42, 45.5, 49, 52.5, 56, 59.5, 63, 66.5, 70, 73.5},
	"light3": {54, 59.4, 64.8, 70.2, 75.6, 81, 86.4, 91.8, 97.2, 102.6, 108, 113.4},
	"light4": {105, 115.5, 126, 136.5, 147, 157.5, 168, 178.5, 189, 199.5, 210, 220.5},
}

// CN_PC_3217420 hero 101014, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 60, 8, 5, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 220, 32, 11, 26, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 380, 56, 16, 51, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 560, 80, 21, 89, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 700, 96, 28, 154, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 880, 112, 38, 199, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1080, 136, 44, 263, 7, 5, 7, 5),
	8:  combat.NewAscension(5, 1200, 160, 57, 321, 9, 7, 7, 5),
	9:  combat.NewAscension(5, 1480, 188, 71, 372, 9, 9, 7, 7),
	10: combat.NewAscension(5, 1760, 240, 86, 378, 9, 9, 9, 11),
	11: combat.NewAscension(5, 2080, 288, 102, 397, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2420, 344, 119, 416, 11, 11, 11, 11),
}

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "邪祟勿扰", Description: "每次木棺冲击全队回复2点星决蓄能；星鸣技伤害倍率提高10%。"},
		{Name: "百毒不侵", Description: "召唤木棺时冲击一次，造成150%攻击力伤害，全队超限会心率提高15%，持续24秒。"},
		{Name: "天地正气", Description: "攻击力+50，能量回复增幅+5%，冰属性伤害+8%。", Attack: 50, Bonuses: []combat.Buff{{EnergyRecharge: .05}, {Element: "ice", ElementalDamage: .08}}},
		{Name: "灵光护体", Description: "星鸣技直接召唤第二型木棺，额外获得1枚冰印记。"},
		{Name: "清净归位", Description: "防御力+60，生命值+800，冰属性伤害+8%。", Defense: 60, HP: 800, Bonuses: []combat.Buff{{Element: "ice", ElementalDamage: .08}}},
		{Name: "魂安身宁", Description: "鼓起勇气每层全属性伤害额外提高10%。魂影命中后降低目标4%防御力，至多3层，持续24秒。"},
	},
	Ascensions: ascensions,
	ID:         "lanxiangzi", Name: "兰香子", Role: "增幅", Element: "ice", Elements: []string{"ice", "dark"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		"summonShock": {EnergyGain: .28, ToughnessRatio: .0722},
		"light1":      {EnergyGain: 0.5699, ToughnessRatio: 0.1416},
		"light2":      {EnergyGain: 1.2597, ToughnessRatio: 0.3165},
		"light3":      {EnergyGain: 1.35, ToughnessRatio: 0.333},
		"light4":      {EnergyGain: 2.1196, ToughnessRatio: 0.5332},
		"heavy":       {EnergyGain: 2.0293, ToughnessRatio: 0.4998},
		"e":           {EnergyGain: 2, ToughnessRatio: 0.5},
		"q":           {EnergyGain: 0, ToughnessRatio: 2.1502},
		"qSummon":     {EnergyGain: 0, ToughnessRatio: 4.4666},
		"exit":        {EnergyGain: 3.97, ToughnessRatio: 0.9916},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, skillLevels: ascensions[b.Ascension].SkillLevels}
	},
}
