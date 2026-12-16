package pepe

import "maple/combat"

// 公测客户端 3217420 的基础等级面板，未叠加临阶。百分比技能表按游戏等级从 1 开始。
var levels = map[int]combat.Stats{
	1:   {HP: 243, Attack: 50, Defense: 3, Overlimit: 6, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 417, Attack: 87, Defense: 12, Overlimit: 15, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 615, Attack: 127, Defense: 22, Overlimit: 25, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 863, Attack: 177, Defense: 32, Overlimit: 35, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1112, Attack: 228, Defense: 41, Overlimit: 50, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1505, Attack: 308, Defense: 59, Overlimit: 70, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 1899, Attack: 389, Defense: 79, Overlimit: 90, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2295, Attack: 470, Defense: 99, Overlimit: 110, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2739, Attack: 560, Defense: 118, Overlimit: 140, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3188, Attack: 651, Defense: 138, Overlimit: 170, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3586, Attack: 732, Defense: 158, Overlimit: 200, CritRate: 0.05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":       {322, 354, 386, 419, 451, 483, 515, 547, 580, 612, 644, 676},
	"heavy":       {60, 66, 72, 78, 84, 90, 96, 102, 108, 114, 120, 126},
	"e":           {180, 198, 216, 234, 252, 270, 288, 306, 324, 342, 360, 378},
	"eLight":      {180, 198, 216, 234, 252, 270, 288, 306, 324, 342, 360, 378},
	"q":           {950, 1045, 1140, 1235, 1330, 1425, 1520, 1615, 1710, 1805, 1900, 1995},
	"qLight":      {375, 413, 450, 488, 525, 563, 600, 638, 675, 713, 750, 788},
	"entry":       {250, 275, 300, 325, 350, 375, 400, 425, 450, 475, 500, 525},
	"light1":      {25, 27.5, 30, 32.5, 35, 37.5, 40, 42.5, 45, 47.5, 50, 52.5},
	"light2":      {55, 60.5, 66, 71.5, 77, 82.5, 88, 93.5, 99, 104.5, 110, 115.5},
	"light3":      {64, 70.4, 76.8, 83.2, 89.6, 96, 102.4, 108.8, 115.2, 121.6, 128, 134.4},
	"light4":      {178, 195.8, 213.6, 231.4, 249.2, 267, 284.8, 302.6, 320.4, 338.2, 356, 373.8},
	"heavyEarth1": {135, 148.5, 162, 175.5, 189, 202.5, 216, 229.5, 243, 256.5, 270, 283.5},
	"heavyEarth2": {200, 220, 240, 260, 280, 300, 320, 340, 360, 380, 400, 420},
	"heavyEarth3": {240, 264, 288, 312, 336, 360, 384, 408, 432, 456, 480, 504},
	"heavyEarth4": {300, 330, 360, 390, 420, 450, 480, 510, 540, 570, 600, 630},
	"heavyLight1": {100, 110, 120, 130, 140, 150, 160, 170, 180, 190, 200, 210},
	"heavyLight2": {100, 110, 120, 130, 140, 150, 160, 170, 180, 190, 200, 210},
	"heavyLight3": {120, 132, 144, 156, 168, 180, 192, 204, 216, 228, 240, 252},
	"heavyLight4": {250, 275, 300, 325, 350, 375, 400, 425, 450, 475, 500, 525},
}

// CN_PC_3217420 hero 101008, numeric.ranks. Each row includes the five runes of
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

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "抱竹吐纳", Description: "星鸣技命中后，目标防御力降低20%，自身攻击力提高20%，持续10秒。"},
		{Name: "松心调气", Description: "星携技后获得阴阳聚气，并提高20%暴击率，持续10秒。"},
		{Name: "伏身守势", Description: "攻击力+50，受到伤害-5%，地属性伤害+8%。", Attack: 50, Bonuses: []combat.Buff{{Reduction: .05}, {Element: "earth", ElementalDamage: .08}}},
		{Name: "圆腹纳元", Description: "阴阳聚气期间防御力提高30%，暴击伤害提高50%。"},
		{Name: "一炁两色", Description: "攻击力+50，暴击率+4%，光属性伤害+8%。", Attack: 50, Bonuses: []combat.Buff{{CritRate: .04}, {Element: "light", ElementalDamage: .08}}},
		{Name: "黑白合息", Description: "强化重击伤害倍率提高35%。"},
	},
	Ascensions: ascensions,
	ID:         "pepe", Name: "佩佩", Role: "爆发", Element: "earth", Elements: []string{"earth", "light"},
	Levels: levels, Skills: skills, BreakPower: 560,
	Resources: map[string]combat.Resource{
		"light1": {EnergyGain: .5, ToughnessRatio: .125},
		"light2": {EnergyGain: 2 * .5799, ToughnessRatio: 2 * .1458, Hits: 2},
		"light3": {EnergyGain: 4 * .3, ToughnessRatio: 4 * .075, Hits: 4},
		"light4": {EnergyGain: 7 * .4399, ToughnessRatio: 7 * .1107, Hits: 7},
		"heavy":  {EnergyGain: 4 * .46, ToughnessRatio: 4 * .1145, Hits: 4},
		// 10100843 的地伤替换元素 182/184/186/188 只提高伤害，削韧与回能不变。
		"empowered1":      {EnergyGain: .92, ToughnessRatio: .2291},
		"empowered1Light": {EnergyGain: .92, ToughnessRatio: .2291, Element: "light"},
		"empowered2":      {EnergyGain: .92, ToughnessRatio: .2291},
		"empowered2Light": {EnergyGain: .92, ToughnessRatio: .2291, Element: "light"},
		"empowered3":      {EnergyGain: 3 * .6, ToughnessRatio: 3 * .15, Hits: 3},
		"empowered3Light": {EnergyGain: 2 * .6, ToughnessRatio: 2 * .15, Hits: 2, Element: "light"},
		"empowered4":      {EnergyGain: 4 * .4399, ToughnessRatio: 4 * .1111, Hits: 4},
		"empowered4Light": {EnergyGain: 5 * .4399, ToughnessRatio: 5 * .1111, Hits: 5, Element: "light"},
		"e":               {EnergyGain: .3, ToughnessRatio: .0757},
		"eTail":           {EnergyGain: 4 * .3, ToughnessRatio: 4 * .0757, Hits: 4},
		"eLight":          {EnergyGain: 6 * .3, ToughnessRatio: 6 * .0757, Hits: 6, Element: "light"},
		// 10100813 弹体接触次数随目标变化。按木桩全中，以 1 级地伤 950% 反推
		// 080 命中七次（7×75+300+125），另计 084 或 190、088 各一次。光伤为 081、087。
		"q":         {ToughnessRatio: 7 * .2447, Hits: 7},
		"qTail":     {ToughnessRatio: 2 * .2447, Hits: 2},
		"qLight":    {ToughnessRatio: .2447, Element: "light"},
		"entry":     {EnergyGain: .8799, ToughnessRatio: .2187},
		"entryTail": {EnergyGain: 3 * .8799, ToughnessRatio: 3 * .2187, Hits: 3},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, skillLevels: ascensions[b.Ascension].SkillLevels}
	},
}
