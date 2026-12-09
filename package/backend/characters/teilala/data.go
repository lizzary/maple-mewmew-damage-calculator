package teilala

import "maple/combat"

// 忒拉拉，公测 3217420 的基础成长面板与角色 108001 各级技能描述。
var levels = map[int]combat.Stats{
	1:   {HP: 242, Attack: 46, Defense: 2, Overlimit: 12.936, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 415, Attack: 80, Defense: 11, Overlimit: 32.34, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 612, Attack: 117, Defense: 21, Overlimit: 53.9, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 859, Attack: 164, Defense: 31, Overlimit: 75.46, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1107, Attack: 211, Defense: 41, Overlimit: 107.8, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1499, Attack: 286, Defense: 59, Overlimit: 150.92, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 1891, Attack: 361, Defense: 78, Overlimit: 194.04, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2286, Attack: 435, Defense: 98, Overlimit: 237.16, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2728, Attack: 520, Defense: 118, Overlimit: 301.84, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3175, Attack: 604, Defense: 137, Overlimit: 366.52, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3572, Attack: 679, Defense: 157, Overlimit: 431.2, CritRate: 0.05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":        {334, 367, 401, 434, 468, 501, 534, 568, 601, 635, 668, 701},
	"heavy":        {140, 154, 168, 182, 196, 210, 224, 238, 252, 266, 280, 294},
	"derivedHeavy": {360, 396, 432, 468, 504, 540, 576, 612, 648, 684, 720, 756},
	"e":            {144, 158, 173, 187, 202, 216, 230, 245, 259, 274, 288, 302},
	"q":            {50, 55, 60, 65, 70, 75, 80, 85, 90, 95, 100, 105},
	"qWind":        {160, 176, 192, 208, 224, 240, 256, 272, 288, 304, 320, 336},
	"qStrength":    {20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20},
	"entry":        {144, 158, 173, 187, 202, 216, 230, 245, 259, 274, 288, 302},
}

var Definition = combat.Character{
	ID: "teilala", Name: "忒拉拉", Role: "猛攻", Element: "fire", Elements: []string{"fire", "wind"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		"light": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
		"heavy": {EnergyGain: .43 * 5, ToughnessRatio: .5415},
		// 满持续派生重击的左右轨道存在重叠，未确认整招的实际回能和削韧。
		"derivedHeavy": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
		"e":            {EnergyGain: .31 * 9, ToughnessRatio: .6912},
		"q":            {ToughnessRatio: .1296 * 9},
		"entry":        {EnergyGain: .3499 * 9, ToughnessRatio: .783},
	},
	New: func(b combat.Build) combat.Card { return &card{levels: b.Skills} },
}
