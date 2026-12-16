package nuonuo

import "maple/combat"

// 公测客户端 3217420，角色 199003。轻击逐段倍率由各段原生伤害与命中数合计。
var levels = map[int]combat.Stats{
	1:   {HP: 247, Attack: 45, Defense: 3, Overlimit: 5.82, CritRate: .05, CritDamage: 1.5},
	10:  {HP: 425, Attack: 77, Defense: 12, Overlimit: 14.55, CritRate: .05, CritDamage: 1.5},
	20:  {HP: 626, Attack: 113, Defense: 22, Overlimit: 24.25, CritRate: .05, CritDamage: 1.5},
	30:  {HP: 879, Attack: 158, Defense: 32, Overlimit: 33.95, CritRate: .05, CritDamage: 1.5},
	40:  {HP: 1133, Attack: 204, Defense: 42, Overlimit: 48.5, CritRate: .05, CritDamage: 1.5},
	50:  {HP: 1534, Attack: 276, Defense: 60, Overlimit: 67.9, CritRate: .05, CritDamage: 1.5},
	60:  {HP: 1935, Attack: 348, Defense: 81, Overlimit: 87.3, CritRate: .05, CritDamage: 1.5},
	70:  {HP: 2339, Attack: 420, Defense: 101, Overlimit: 106.7, CritRate: .05, CritDamage: 1.5},
	80:  {HP: 2792, Attack: 502, Defense: 121, Overlimit: 135.8, CritRate: .05, CritDamage: 1.5},
	90:  {HP: 3249, Attack: 583, Defense: 142, Overlimit: 164.9, CritRate: .05, CritDamage: 1.5},
	100: {HP: 3655, Attack: 655, Defense: 162, Overlimit: 194, CritRate: .05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":  {336, 370, 403, 437, 470, 504, 538, 571, 605, 638, 672, 706},
	"heavy":  {195, 215, 234, 254, 273, 293, 312, 332, 351, 371, 390, 410},
	"e":      {210, 231, 252, 273, 294, 315, 336, 357, 378, 399, 420, 441},
	"q":      {700, 770, 840, 910, 980, 1050, 1120, 1190, 1260, 1330, 1400, 1470},
	"entry":  {115, 127, 138, 150, 161, 173, 184, 196, 207, 219, 230, 242},
	"light1": {20, 22, 24, 26, 28, 30, 32, 34, 36, 38, 40, 42},
	"light2": {36, 39.6, 43.2, 46.8, 50.4, 54, 57.6, 61.2, 64.8, 68.4, 72, 75.6},
	"light3": {70, 77, 84, 91, 98, 105, 112, 119, 126, 133, 140, 147},
	"light4": {80, 88, 96, 104, 112, 120, 128, 136, 144, 152, 160, 168},
	"light5": {130, 143, 156, 169, 182, 195, 208, 221, 234, 247, 260, 273},
}

// CN_PC_3217420 hero 199003, numeric.ranks. Each row includes the five runes of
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
		{Name: "硬邦邦", Description: "诺诺重击蓄力过程中以及施放重击时，自身受到的伤害降低20%。重击的伤害倍率提高20%。"},
		{Name: "沉甸甸", Description: "诺诺施放星携技后，获得2枚地印记，自身架势破坏效率提高20%，持续15秒。"},
		{Name: "明晃晃", Description: "破韧值提高40点，架势破坏效率提高6%。", BreakPower: 40, Bonuses: []combat.Buff{{BreakEfficiency: .06}}},
		{Name: "亮晶晶", Description: "诺诺施放重击第三段蓄力攻击时，星鸣技冷却时间减少1秒，重击伤害提高15%，持续15秒。"},
		{Name: "黄澄澄", Description: "攻击力提高40点，能量回复增幅提高4%。", Attack: 40, Bonuses: []combat.Buff{{EnergyRecharge: .04}}},
		{Name: "金灿灿", Description: "诺诺造成一次超限伤害后，全队攻击力提高5%，持续24秒，可叠加3层。"},
	},
	Ascensions: ascensions,
	ID:         "nuonuo", Name: "诺诺", Role: "破坏", Element: "earth", Elements: []string{"earth"},
	Levels: levels, Skills: skills, BreakPower: 770,
	Resources: map[string]combat.Resource{
		// 公测 19900301–05，第三段 049×2 + 208×3，第五段 051、052、209×4。
		"light1": {EnergyGain: 2 * .3499, ToughnessRatio: 2 * .0875, Hits: 2},
		"light2": {EnergyGain: 3 * .33, ToughnessRatio: 3 * .0833, Hits: 3},
		"light3": {EnergyGain: 5 * .36, ToughnessRatio: 5 * .09, Hits: 5},
		"light4": {EnergyGain: 2 * .5799, ToughnessRatio: 2 * .1458, Hits: 2},
		"light5": {EnergyGain: 6 * .37, ToughnessRatio: 6 * .093, Hits: 6},
		// 19900343 满蓄和 E/Q 派生共用 148、151、213×3。只有第二击改走 152。
		"heavyHit":   {EnergyGain: 1.35, ToughnessRatio: .3366},
		"heavyBreak": {EnergyGain: 1.35, ToughnessRatio: .9636},
		"heavyTail":  {EnergyGain: 3 * 1.35, ToughnessRatio: 3 * .3366, Hits: 3},
		"eFirst":     {EnergyGain: .8299, ToughnessRatio: .2083},
		"eTail":      {EnergyGain: 4 * .8299, ToughnessRatio: 4 * .2083, Hits: 4},
		// 19900313 消耗 1–3 枚地印记均只替换首击 423 → 424 一次。
		"q":          {ToughnessRatio: .2145},
		"qBreak":     {ToughnessRatio: 3.0931},
		"qTail":      {ToughnessRatio: 7 * .2145, Hits: 7},
		"entryFirst": {EnergyGain: .79, ToughnessRatio: .1966},
		"entryTail":  {EnergyGain: 4 * .79, ToughnessRatio: 4 * .1966, Hits: 4},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
