package ruby

import "maple/combat"

// 公测客户端 3217420 的基础等级面板，未叠加临阶。百分比技能表按游戏等级从 1 开始。
var levels = map[int]combat.Stats{
	1:   {HP: 255, Attack: 57, Defense: 3, Overlimit: 13.332, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 438, Attack: 97, Defense: 12, Overlimit: 33.33, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 645, Attack: 142, Defense: 22, Overlimit: 55.55, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 906, Attack: 199, Defense: 32, Overlimit: 77.77, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1167, Attack: 255, Defense: 42, Overlimit: 111.1, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1581, Attack: 346, Defense: 60, Overlimit: 155.54, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 1994, Attack: 436, Defense: 79, Overlimit: 199.98, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2410, Attack: 527, Defense: 99, Overlimit: 244.42, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2877, Attack: 628, Defense: 119, Overlimit: 311.08, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3348, Attack: 730, Defense: 139, Overlimit: 377.74, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3766, Attack: 821, Defense: 159, Overlimit: 444.4, CritRate: 0.05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":     {90, 99, 108, 117, 126, 135, 144, 153, 162, 171, 180, 189},
	"empowered": {920, 1012, 1104, 1196, 1288, 1380, 1472, 1564, 1656, 1748, 1840, 1932},
	"e":         {143, 157, 172, 186, 200, 215, 229, 243, 257, 272, 286, 300},
	"q":         {1212, 1333, 1454, 1576, 1697, 1818, 1939, 2060, 2182, 2303, 2424, 2545},
	"entry":     {240, 264, 288, 312, 336, 360, 384, 408, 432, 456, 480, 504},
	"heavy":     {0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	"light1":    {16, 17.6, 19.2, 20.8, 22.4, 24, 25.6, 27.2, 28.8, 30.4, 32, 33.6},
	"light2":    {26, 28.6, 31.2, 33.8, 36.4, 39, 41.6, 44.2, 46.8, 49.4, 52, 54.6},
	"light3":    {48, 52.8, 57.6, 62.4, 67.2, 72, 76.8, 81.6, 86.4, 91.2, 96, 100.8},
}

// CN_PC_3217420 hero 103002, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 60, 20, 2, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 200, 64, 8, 0, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 360, 104, 13, 0, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 540, 144, 20, 0, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 700, 188, 29, 0, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 920, 240, 35, 0, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1060, 300, 45, 0, 7, 5, 7, 5),
	8:  combat.NewAscension(5, 1280, 360, 53, 0, 9, 5, 7, 7),
	9:  combat.NewAscension(5, 1520, 420, 69, 0, 9, 9, 7, 7),
	10: combat.NewAscension(5, 1820, 468, 85, 0, 11, 9, 9, 9),
	11: combat.NewAscension(5, 2100, 536, 101, 0, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2460, 604, 117, 0, 11, 11, 11, 11),
}

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "火焰在黎明前低语", Description: "消耗印记后短时间内强化普攻从第七段起算，暴击伤害提高20%，持续15秒。"},
		{Name: "光与影交错的誓言", Description: "星决技末击命中后攻击力提高10%，持续30秒。每枚印记的无限弹药时间延长2秒。"},
		{Name: "子弹穿越梦境", Description: "攻击力+50，暴击伤害+8%，火属性伤害+8%。", Attack: 50, Bonuses: []combat.Buff{{CritDamage: .08}, {Element: "fire", ElementalDamage: .08}}},
		{Name: "与夜色共饮", Description: "星决技额外获得3层红温，上限升至9层，每层额外提高2%造成伤害。"},
		{Name: "流星划过玻璃森林", Description: "攻击力+50，防御穿透+4%，造成伤害+3%。", Attack: 50, Bonuses: []combat.Buff{{DefensePenetration: .04, Damage: .03}}},
		{Name: "未尽的橘红色诗篇", Description: "强化普攻伤害倍率提高15%，每次强化普攻后防御穿透提高0.6%，至多50层，持续至战斗结束。"},
	},
	Ascensions: ascensions,
	ID:         "ruby", Name: "红宝石", Role: "猛攻", Element: "fire", Elements: []string{"fire", "thunder"},
	Levels: levels, Skills: skills, BreakPower: 560,
	Resources: map[string]combat.Resource{
		// 公测 10300201–04，强化连射 139/140 均每击 6.48%，十二段合计 42 击。
		"light1":        {EnergyGain: .5, ToughnessRatio: .125},
		"light2":        {EnergyGain: .7699, ToughnessRatio: .1916},
		"light3":        {EnergyGain: 2 * .6299, ToughnessRatio: 2 * .1583, Hits: 2},
		"empowered":     {EnergyGain: 3 * .2599, ToughnessRatio: 3 * .0648, Hits: 3},
		"empoweredLate": {EnergyGain: 4 * .2599, ToughnessRatio: 4 * .0648, Hits: 4},
		"heavy":         {},
		"e":             {EnergyGain: 7 * .3, ToughnessRatio: 7 * .0761, Hits: 7},
		"q":             {ToughnessRatio: 25 * .1096, Hits: 25},
		"entry":         {EnergyGain: 5 * .5299, ToughnessRatio: 5 * .1333, Hits: 5},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, skillLevels: ascensions[b.Ascension].SkillLevels}
	},
}
