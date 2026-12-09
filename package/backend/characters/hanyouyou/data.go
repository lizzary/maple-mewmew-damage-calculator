package hanyouyou

import "maple/combat"

// 公测客户端 3217420 的基础成长面板和定弦 0 技能数据。技能表中 100 表示 100%。
var levels = map[int]combat.Stats{
	1:   {HP: 197, Attack: 44, Defense: 3, Overlimit: 7.98, CritRate: .05, CritDamage: 1.5},
	10:  {HP: 338, Attack: 75, Defense: 11, Overlimit: 19.95, CritRate: .05, CritDamage: 1.5},
	20:  {HP: 498, Attack: 110, Defense: 20, Overlimit: 33.25, CritRate: .05, CritDamage: 1.5},
	30:  {HP: 699, Attack: 154, Defense: 30, Overlimit: 46.55, CritRate: .05, CritDamage: 1.5},
	40:  {HP: 901, Attack: 198, Defense: 39, Overlimit: 66.5, CritRate: .05, CritDamage: 1.5},
	50:  {HP: 1219, Attack: 268, Defense: 56, Overlimit: 93.1, CritRate: .05, CritDamage: 1.5},
	60:  {HP: 1538, Attack: 338, Defense: 74, Overlimit: 119.7, CritRate: .05, CritDamage: 1.5},
	70:  {HP: 1859, Attack: 408, Defense: 93, Overlimit: 146.3, CritRate: .05, CritDamage: 1.5},
	80:  {HP: 2219, Attack: 486, Defense: 111, Overlimit: 186.2, CritRate: .05, CritDamage: 1.5},
	90:  {HP: 2582, Attack: 565, Defense: 130, Overlimit: 226.1, CritRate: .05, CritDamage: 1.5},
	100: {HP: 2905, Attack: 635, Defense: 148, Overlimit: 266, CritRate: .05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":     {380, 418, 456, 494, 532, 570, 608, 646, 684, 722, 760, 798},
	"heavy":     {15, 17, 18, 20, 21, 23, 24, 26, 27, 29, 30, 32},
	"fireworks": {15, 17, 18, 20, 21, 23, 24, 26, 27, 29, 30, 32},
	"e":         {105, 116, 126, 137, 147, 158, 168, 179, 189, 200, 210, 221},
	"q":         {390, 429, 468, 507, 546, 585, 624, 663, 702, 741, 780, 819},
	"exit":      {130, 143, 156, 169, 182, 195, 208, 221, 234, 247, 260, 273},
}

var Definition = combat.Character{
	ID: "hanyouyou", Name: "寒悠悠", Role: "增幅", Element: "fire", Elements: []string{"fire", "wood"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		// 无法从原生轨道闭合五段普攻的 380% 总倍率，回能与削韧按缺失值处理。
		"light":        {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
		"heavy":        {EnergyGain: 4 * .5099, ToughnessRatio: 4 * .127},
		"heavyIgnite":  {EnergyGain: 5 * .4099, ToughnessRatio: 5 * .1016},
		"heavy2":       {EnergyGain: 6 * .3899, ToughnessRatio: 6 * .0986},
		"heavy2Ignite": {EnergyGain: 5 * .4699, ToughnessRatio: 5 * .1183},
		"e":            {EnergyGain: 7 * .4799, ToughnessRatio: 7 * .119},
		"q":            {ToughnessRatio: 7 * .2869},
		"exit":         {EnergyGain: 5 * .93, ToughnessRatio: 5 * .2333},
	},
	New: func(b combat.Build) combat.Card { return &card{levels: b.Skills} },
}
