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

var Definition = combat.Character{
	ID: "ruby", Name: "红宝石", Role: "猛攻", Element: "fire", Elements: []string{"fire", "thunder"},
	Levels: levels, Skills: skills, BreakPower: 560,
	Resources: map[string]combat.Resource{
		"light1":    {EnergyGain: 0.5, ToughnessRatio: 0.125},
		"light2":    {EnergyGain: 0.7699, ToughnessRatio: 0.1916},
		"light3":    {EnergyGain: 1.2598, ToughnessRatio: 0.3166},
		"empowered": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
		"heavy":     {EnergyGain: 0, ToughnessRatio: 0},
		"e":         {EnergyGain: 2.1, ToughnessRatio: 0.5327},
		"q":         {EnergyGain: 0, ToughnessRatio: 2.74},
		"entry":     {EnergyGain: 2.6495, ToughnessRatio: 0.6665},
	},
	New: func(b combat.Build) combat.Card { return &card{skillLevels: b.Skills} },
}
