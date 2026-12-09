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
var Definition = combat.Character{
	ID: "luluka", Name: "璐璐卡", Role: "赋予", Element: "water", Elements: []string{"water", "ice"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		"light": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing}, "heavy": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing}, "e": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing}, "q": {ToughnessRatio: 1.9416}, "exit": {},
	},
	New: func(b combat.Build) combat.Card { return &card{levels: b.Skills} },
}
