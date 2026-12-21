package moyin

import (
	"maple/characters/progression"
	"maple/combat"
)

var lightThunder = [...]float64{14, 30, 56, 94, 169}
var lightWind = [...]float64{14, 29, 70, 54, 36}

// 10900101–05 的普攻跳转及末段全技能打断。
var lightFrames = [...]int{16, 35, 65, 64, 78}

const (
	heavyFrames  = 83  // 10900110。
	eFrames      = 40  // 10900112 和入场均能直接接 10900143。
	entryFrames  = 108 // 10900121。
	followFrames = 33  // 10900143，17217271627580000 接第四段。
	qFrames      = 235 // 10900113。
)

var (
	qTimeStop     = combat.StopMS(combat.FramesMS(125)) // 10900113
	entryTimeStop = combat.StopMS(combat.FramesMS(65))  // 10900121
)

// 公测 3217420：hero-loadout 的基础面板，角色 109001 的各级技能与命中资源表。
var levels = map[int]combat.Stats{
	1:   {HP: 256, Attack: 56, Defense: 3, Overlimit: 13.068, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 439, Attack: 97, Defense: 12, Overlimit: 32.67, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 647, Attack: 142, Defense: 22, Overlimit: 54.45, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 909, Attack: 199, Defense: 33, Overlimit: 76.23, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1171, Attack: 256, Defense: 43, Overlimit: 108.9, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1586, Attack: 347, Defense: 62, Overlimit: 152.46, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 2001, Attack: 437, Defense: 82, Overlimit: 196.02, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2419, Attack: 528, Defense: 103, Overlimit: 239.58, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2887, Attack: 630, Defense: 124, Overlimit: 304.92, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3360, Attack: 732, Defense: 144, Overlimit: 370.26, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3780, Attack: 823, Defense: 165, Overlimit: 435.6, CritRate: 0.05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":       progression.Percentages(363),
	"lightWind":   progression.Percentages(203),
	"heavy":       progression.Percentages(189),
	"e":           progression.Percentages(144),
	"eFollow":     progression.Percentages(126),
	"q":           progression.Percentages(684),
	"entry":       progression.Percentages(180),
	"entryFollow": progression.Percentages(126),
}

// CN_PC_3217420 hero 109001, numeric.ranks. Each row includes the five runes of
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
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 1.6699, KiboEnergyGain: 6.5, AttackFrames: 50}, // 109001292

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "标记", Description: "雷属性伤害提高25%。普攻第四、五段期间韧性提高。", Bonuses: []combat.Buff{{Element: "thunder", ElementalDamage: .25}}},
		{Name: "劈割", Description: "造成超限伤害时，超限强度提高20%，持续15秒，并恢复3点星决蓄能。"},
		{Name: "锯切", Description: "超限强度+50，超限会心率+5%，雷属性伤害+8%。", Overlimit: 50, Bonuses: []combat.Buff{{OverlimitCritRate: .05}, {Element: "thunder", ElementalDamage: .08}}},
		{Name: "成型", Description: "消耗风或雷印记时，对应属性伤害增幅提高20%，持续10秒。"},
		{Name: "抛光", Description: "超限强度+50，受到伤害-5%，风属性伤害+8%。", Overlimit: 50, Bonuses: []combat.Buff{{Reduction: .05}, {Element: "wind", ElementalDamage: .08}}},
		{Name: "夺目", Description: "消耗雷印记时超限会心率提高20%，持续12秒。获得璀璨时超限强度提高10%，持续8秒，至多3层，星决技后清空。"},
	},
	Ascensions: ascensions,
	ID:         "moyin", Name: "末音", Role: "猛攻", Element: "thunder", Elements: []string{"thunder", "wind"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		// 公测 10900101–05 五段普攻分别按雷、风命中数分组，合计削韧 132.49% 和 78.99%。
		"light1":     {EnergyGain: .27, KiboEnergyGain: 1.0399, ToughnessRatio: .0666},
		"light1Wind": {EnergyGain: .27, KiboEnergyGain: 1.0399, ToughnessRatio: .0666, Element: "wind"},
		"light2":     {EnergyGain: 3 * .2599, KiboEnergyGain: 3 * 1.0099, ToughnessRatio: 3 * .0645, Hits: 3},
		"light2Wind": {EnergyGain: .2599, KiboEnergyGain: 1.0099, ToughnessRatio: .0645, Element: "wind"},
		"light3":     {EnergyGain: 4 * .2399, KiboEnergyGain: 4 * 0.9399, ToughnessRatio: 4 * .0601, Hits: 4},
		"light3Wind": {EnergyGain: 5 * .2399, KiboEnergyGain: 5 * 0.9399, ToughnessRatio: 5 * .0601, Hits: 5, Element: "wind"},
		"light4":     {EnergyGain: 4 * .3, KiboEnergyGain: 4 * 1.19, ToughnessRatio: 4 * .0761, Hits: 4},
		"light4Wind": {EnergyGain: 3 * .3, KiboEnergyGain: 3 * 1.19, ToughnessRatio: 3 * .0761, Hits: 3, Element: "wind"},
		"light5":     {EnergyGain: 8 * .2599, KiboEnergyGain: 8 * 1.0099, ToughnessRatio: 8 * .065, Hits: 8},
		"light5Wind": {EnergyGain: 2 * .2599, KiboEnergyGain: 2 * 1.0099, ToughnessRatio: 2 * .065, Hits: 2, Element: "wind"},
		"heavy":      {EnergyGain: 3 * .92, KiboEnergyGain: 3 * 3.5999, ToughnessRatio: 3 * .2305, Hits: 3},
		"e":          {EnergyGain: 4 * .33, KiboEnergyGain: 4 * 1.2999, ToughnessRatio: 4 * .0833, Hits: 4},
		"follow":     {EnergyGain: 3 * .37, KiboEnergyGain: 3 * 1.4299, ToughnessRatio: 3 * .0916, Hits: 3, Action: combat.E}, // 109001302 两种追击均带 302。
		"q":          {ToughnessRatio: 12 * .1631, Hits: 12},
		"entry":      {EnergyGain: 4 * .8999, KiboEnergyGain: 4 * 3.5099, ToughnessRatio: 4 * .225, Hits: 4},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, skillLevels: ascensions[b.Ascension].SkillLevels}
	},
}
