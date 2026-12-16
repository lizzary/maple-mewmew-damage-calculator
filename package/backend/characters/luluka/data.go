package luluka

import "maple/combat"

// 客户端 3217420 的基础成长面板和定弦 0 技能百分比。附加效果随所属动作的技能等级成长。
var levels = map[int]combat.Stats{
	1:   {HP: 267, Attack: 51, Defense: 3, Overlimit: 7.128, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 459, Attack: 88, Defense: 12, Overlimit: 17.82, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 676, Attack: 130, Defense: 22, Overlimit: 29.7, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 949, Attack: 181, Defense: 33, Overlimit: 41.58, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1223, Attack: 233, Defense: 43, Overlimit: 59.4, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1656, Attack: 316, Defense: 62, Overlimit: 83.16, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 2089, Attack: 398, Defense: 82, Overlimit: 106.92, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2526, Attack: 481, Defense: 103, Overlimit: 130.68, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 3015, Attack: 574, Defense: 124, Overlimit: 166.32, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3508, Attack: 667, Defense: 144, Overlimit: 201.96, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3947, Attack: 750, Defense: 165, Overlimit: 237.6, CritRate: 0.05, CritDamage: 1.5},
}
var skills = map[string][]float64{
	"light":       {142, 156, 170, 185, 199, 213, 227, 241, 256, 270, 284, 298},
	"heavy":       {240, 264, 288, 312, 336, 360, 384, 408, 432, 456, 480, 504},
	"heavy2":      {130, 143, 156, 169, 182, 195, 208, 221, 234, 247, 260, 273},
	"defense":     {10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21},
	"e":           {160, 176, 192, 208, 224, 240, 256, 272, 288, 304, 320, 336},
	"wisdomCrit":  {10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10},
	"q":           {150, 165, 180, 195, 210, 225, 240, 255, 270, 285, 300, 315},
	"courageCrit": {10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21},
	"arrival":     {170, 187, 204, 221, 238, 255, 272, 289, 306, 323, 340, 357},
	"bite":        {28, 31, 34, 36, 39, 42, 45, 48, 50, 53, 56, 59},
	"tear":        {35, 39, 42, 46, 49, 53, 56, 60, 63, 67, 70, 74},
	"icicle":      {40, 44, 48, 52, 56, 60, 64, 68, 72, 76, 80, 84},
	"exit":        {3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3},
}

// CN_PC_3217420 hero 108002, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 20, 16, 5, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 180, 56, 11, 0, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 380, 92, 15, 0, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 580, 124, 23, 0, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 780, 160, 32, 0, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 1040, 204, 38, 0, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1220, 260, 47, 0, 5, 5, 7, 7),
	8:  combat.NewAscension(5, 1440, 320, 55, 0, 7, 7, 7, 7),
	9:  combat.NewAscension(5, 1720, 376, 70, 0, 7, 9, 7, 9),
	10: combat.NewAscension(5, 2020, 424, 86, 0, 9, 9, 9, 11),
	11: combat.NewAscension(5, 2340, 484, 102, 0, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2700, 540, 121, 0, 11, 11, 11, 11),
}

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "祖灵啊，请回应我", Description: "智慧之灵在场20秒，召唤时全队暴击伤害提高20%，持续24秒。"},
		{Name: "借我片刻的力量", Description: "重击期间受到伤害降低70%。星携技治疗主控角色时为其恢复5点星决蓄能。"},
		{Name: "思念化为指引", Description: "生命值+800，治疗加成+12%，能量回复增幅+5%。", HP: 800, Bonuses: []combat.Buff{{HealingBonus: .12, EnergyRecharge: .05}}},
		{Name: "灵魂彼此相连", Description: "星决技后4秒内可直接施放第三段蓄力重击。活力之灵每次治疗时自身额外恢复1点星决蓄能。"},
		{Name: "献上万物的祝福", Description: "防御力+60，生命值+800，治疗加成+12%。", Defense: 60, HP: 800, Bonuses: []combat.Buff{{HealingBonus: .12}}},
		{Name: "直到一切安宁", Description: "勇气之灵生命上限提高100%，攻击命中后降低目标20%防御力，持续6秒。萨满的祈愿暴击伤害增幅额外提高30%。"},
	},
	Ascensions: ascensions,
	ID:         "luluka", Name: "璐璐卡", Role: "赋予", Element: "water", Elements: []string{"water", "ice"},
	Levels: levels, Skills: skills, BreakPower: 375,
	// 公测 3217420，10800201–03、10、12、13。智慧之灵撞击与勇气之灵
	//（108002099–102）均不削韧。Q 仅本体 108002041 计一次。
	Resources: map[string]combat.Resource{
		"light1": {EnergyGain: 2 * .37, ToughnessRatio: 2 * .0916, Hits: 2},
		"light2": {EnergyGain: 2 * .4799, ToughnessRatio: 2 * .1208, Hits: 2},
		"light3": {EnergyGain: 10 * .2899, ToughnessRatio: 10 * .0725, Hits: 10},
		// 默认满蓄和四弦直接三蓄均走 108002135/253/249 的 4 + 1 + 4 击。
		"heavy": {EnergyGain: 9 * .7599, ToughnessRatio: 9 * .1898, Hits: 9},
		"e":     {},
		"q":     {ToughnessRatio: 1.9416, Untagged: true}, // 108002041 标 310，无 303。
		"exit":  {},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
