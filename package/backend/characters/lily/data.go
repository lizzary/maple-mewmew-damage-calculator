package lily

import (
	"maple/characters/progression"
	"maple/combat"
)

// 10200101–05 前四段直接衔接下一段，第五段取首次允许普攻。
var lightFrames = [...]int{19, 32, 40, 42, 56}

const (
	heavyFrames = 55  // 10200110 分轨 0，五击轨 17217140971690000
	eFrames     = 93  // 10200112 五击轨 17199183579400001
	qFrames     = 276 // 10200113
)

var qTimeStop = combat.StopMS(combat.FramesMS(140)) // 10200113

const (
	windDuration  = 24000
	windBonus     = 0.20
	skillCooldown = 18000
	guardDuration = 6000
)

// 基础面板取自星原档案室的等级成长表。未叠加进阶节点。
var levels = map[int]combat.Stats{
	1:   {HP: 245, Attack: 43, Defense: 3, Overlimit: 8.316, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 421, Attack: 74, Defense: 13, Overlimit: 20.79, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 621, Attack: 108, Defense: 24, Overlimit: 34.65, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 871, Attack: 151, Defense: 35, Overlimit: 48.51, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1123, Attack: 195, Defense: 46, Overlimit: 69.3, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1521, Attack: 264, Defense: 65, Overlimit: 97.02, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 1919, Attack: 333, Defense: 87, Overlimit: 124.74, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2319, Attack: 402, Defense: 109, Overlimit: 152.46, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2768, Attack: 479, Defense: 131, Overlimit: 194.04, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3222, Attack: 557, Defense: 153, Overlimit: 235.62, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3624, Attack: 626, Defense: 175, Overlimit: 277.2, CritRate: 0.05, CritDamage: 1.5},
}

// 皇家枪术的 light 一栏是整套五段的总倍率，exit 一栏是减伤百分比。
var skills = map[string][]float64{
	"light": progression.Percentages(245),
	"heavy": progression.Percentages(60),
	"e":     progression.Percentages(200),
	"q":     progression.Percentages(400),
	"exit":  {19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30},
}

// 10200101–05 各段分别命中 3、4、6、5、5 次。
var lightBase = [...]float64{15, 25, 45, 70, 90}

// CN_PC_3217420 hero 102001, numeric.ranks. Each row includes the five runes of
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
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 2.23, KiboEnergyGain: 8.71, AttackFrames: 48}, // 102001138

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "巡礼初誓", Description: "「意志」效果的持续时间变为永久。「意志」效果触发精准防御或完美招架时，敌方受到的风属性伤害提高15%，持续15秒。"},
		{Name: "随风绒羽", Description: "莉莉施放星携技后，额外使全队造成的风属性伤害提高15%，持续15秒。"},
		{Name: "坚韧心盾", Description: "攻击力提高40点，能量回复增幅提高4%。", Attack: 40, Bonuses: []combat.Buff{{EnergyRecharge: .04}}},
		{Name: "天翔光耀", Description: "「意志」效果触发精准防御或完美招架时，使主控角色的攻击力提高10%，持续24秒。莉莉的星鸣技伤害倍率提高20%。"},
		{Name: "皇家决意", Description: "防御力提高50点，生命值提高600点。", Defense: 50, HP: 600},
		{Name: "永恒盟约", Description: "「意志」效果触发精准防御或完美招架时，提供的增益效果获得强化，攻击力提高至15%。莉莉的星鸣技伤害倍率提高20%。"},
	},
	Ascensions: ascensions,
	ID:         "lily", Name: "莉莉", Role: "增幅", Element: "wind", Elements: []string{"wind"},
	Levels: levels, Skills: skills,
	BreakPower: 375,
	// 公测 3217420，10200101–05、10、12、13 同目标命中数。骑士加护只施加守护。
	Resources: map[string]combat.Resource{
		"light1": {EnergyGain: .6297, KiboEnergyGain: 3 * 0.8199, ToughnessRatio: .1581, Hits: 3},
		"light2": {EnergyGain: 1.12, KiboEnergyGain: 4 * 1.07, ToughnessRatio: .2748, Hits: 4},
		"light3": {EnergyGain: 1.3194, KiboEnergyGain: 6 * 0.87, ToughnessRatio: .333, Hits: 6},
		"light4": {EnergyGain: 1.4, KiboEnergyGain: 5 * 1.09, ToughnessRatio: .35, Hits: 5},
		"light5": {EnergyGain: 2.75, KiboEnergyGain: 5 * 2.13, ToughnessRatio: .683, Hits: 5},
		"heavy":  {EnergyGain: 2.45, KiboEnergyGain: 5 * 1.9199, ToughnessRatio: .6165, Hits: 5},
		"e":      {EnergyGain: 3.10, KiboEnergyGain: 5 * 2.42, ToughnessRatio: .775, Hits: 5},
		"q":      {ToughnessRatio: 2.2992, Hits: 12},
		"exit":   {},
	},
	New: func(build combat.Build) combat.Card {
		return &card{tuning: build.Tuning, skillLevels: ascensions[build.Ascension].SkillLevels}
	},
}
