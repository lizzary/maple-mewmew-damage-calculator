package hanyouyou

import (
	"maple/characters/progression"
	"maple/combat"
)

// 10100301–05 的普攻衔接帧，末两段的爆弹不延长站场。
var lightFrames = [...]int{18, 38, 32, 51, 85}

const (
	heavyFrames  = 61  // 10100310 允许攻击键接 10100341
	heavy2Frames = 71  // 10100341 的第 32 帧打断轨已静音
	eFrames      = 93  // 10100312、二弦 10100343 的普攻窗口相同
	qFrames      = 241 // 10100313
)

var qTimeStop = combat.StopMS(combat.FramesMS(151)) // 10100313

// 公测客户端 3217420 的基础成长面板和定弦 0 技能数据。技能表中 100 表示 100%。
var levels = map[int]combat.Stats{
	1:   {HP: 196, Attack: 43, Defense: 2, Overlimit: 7.98, CritRate: .05, CritDamage: 1.5},
	10:  {HP: 338, Attack: 75, Defense: 11, Overlimit: 19.95, CritRate: .05, CritDamage: 1.5},
	20:  {HP: 497, Attack: 110, Defense: 20, Overlimit: 33.25, CritRate: .05, CritDamage: 1.5},
	30:  {HP: 698, Attack: 153, Defense: 29, Overlimit: 46.55, CritRate: .05, CritDamage: 1.5},
	40:  {HP: 900, Attack: 197, Defense: 38, Overlimit: 66.5, CritRate: .05, CritDamage: 1.5},
	50:  {HP: 1219, Attack: 267, Defense: 55, Overlimit: 93.1, CritRate: .05, CritDamage: 1.5},
	60:  {HP: 1537, Attack: 337, Defense: 74, Overlimit: 119.7, CritRate: .05, CritDamage: 1.5},
	70:  {HP: 1859, Attack: 407, Defense: 92, Overlimit: 146.3, CritRate: .05, CritDamage: 1.5},
	80:  {HP: 2218, Attack: 486, Defense: 111, Overlimit: 186.2, CritRate: .05, CritDamage: 1.5},
	90:  {HP: 2582, Attack: 565, Defense: 129, Overlimit: 226.1, CritRate: .05, CritDamage: 1.5},
	100: {HP: 2904, Attack: 635, Defense: 148, Overlimit: 266, CritRate: .05, CritDamage: 1.5},
}

// 10100301–03 和召唤物 48005901、48006001，末两段的球与三次爆弹均按同档升级。
var lightStageRatio = [...]float64{18, 40, 42, 80, 200}

var skills = map[string][]float64{
	"light":     progression.Percentages(380),
	"heavy":     progression.Percentages(15),
	"fireworks": progression.Percentages(15),
	"e":         progression.Percentages(105),
	"q":         progression.Percentages(390),
	"exit":      progression.Percentages(130),
}

// CN_PC_3217420 hero 101003, numeric.ranks. Each row includes the five runes of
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
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 1.33, KiboEnergyGain: 5.1999, AttackFrames: 50}, // 101003131

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "谜图指向", Description: "寒悠悠施放重击时，自身韧性效果提升1级。被引爆「焰火」的敌方，受到的火属性伤害提高12%，持续24秒。"},
		{Name: "精密测算", Description: "寒悠悠的星鸣技可充能2次。星鸣技伤害倍率提高8%。"},
		{Name: "咔嗒轻响", Description: "攻击力提高40点，能量回复增幅提高4%。", Attack: 40, Bonuses: []combat.Buff{{EnergyRecharge: .04}}},
		{Name: "齿轮旋转", Description: "寒悠悠施放星鸣技，使全队获得1层「灼灼」效果。寒悠悠拥有「灼灼」效果时，普攻第五段与精准防御每次命中敌方，自身额外恢复5点星决蓄能。寒悠悠的星决技伤害倍率提高10%。"},
		{Name: "锁扣解开", Description: "防御力提高50点，生命值提高600点。", Defense: 50, HP: 600},
		{Name: "宝物登场", Description: "寒悠悠的星决技命中被赋予「焰火」效果的敌方后，全队火属性伤害提高16%，持续24秒。"},
	},
	Ascensions: ascensions,
	ID:         "hanyouyou", Name: "寒悠悠", Role: "增幅", Element: "fire", Elements: []string{"fire", "wood"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		// 公测 10100301，末两段各按球与三次爆弹结算（156/182、157/179）。
		"light1": {EnergyGain: .6, KiboEnergyGain: 2.3399, ToughnessRatio: .15},
		"light2": {EnergyGain: 2 * .6299, KiboEnergyGain: 2 * 2.47, ToughnessRatio: 2 * .1583, Hits: 2},
		"light3": {EnergyGain: 3 * .36, KiboEnergyGain: 3 * 1.3899, ToughnessRatio: 3 * .0888, Hits: 3},
		"light4": {EnergyGain: 4 * .43, KiboEnergyGain: 4 * 1.6599, ToughnessRatio: 4 * .1062, Hits: 4},
		"light5": {EnergyGain: 4 * .7099, KiboEnergyGain: 4 * 2.7599, ToughnessRatio: 4 * .177, Hits: 4},
		// 066 球与 105 追击有重击标签；104 追击和 017 踢球仅有 22、31。
		"heavy":        {EnergyGain: .5099, KiboEnergyGain: 1.98, ToughnessRatio: .127},
		"heavyFollow":  {EnergyGain: 3 * .5099, KiboEnergyGain: 3 * 1.98, ToughnessRatio: 3 * .127, Hits: 3, Untagged: true},
		"heavyIgnite":  {EnergyGain: 5 * .4099, KiboEnergyGain: 5 * 1.59, ToughnessRatio: 5 * .1016, Hits: 5},
		"heavy2":       {EnergyGain: .3899, KiboEnergyGain: 1.5399, ToughnessRatio: .0986, Untagged: true},
		"heavy2Follow": {EnergyGain: 5 * .3899, KiboEnergyGain: 5 * 1.5399, ToughnessRatio: 5 * .0986, Hits: 5},
		"heavy2Ignite": {EnergyGain: 5 * .4699, KiboEnergyGain: 5 * 1.85, ToughnessRatio: 5 * .1183, Hits: 5},
		"e":            {EnergyGain: 7 * .4799, KiboEnergyGain: 7 * 1.86, ToughnessRatio: 7 * .119, Hits: 7},
		"q":            {ToughnessRatio: 7 * .2869, Hits: 7},
		"exit":         {EnergyGain: 5 * .93, KiboEnergyGain: 5 * 3.64, ToughnessRatio: 5 * .2333, Hits: 5, Element: "wood"},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
