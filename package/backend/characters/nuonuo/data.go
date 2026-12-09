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

var Definition = combat.Character{
	ID: "nuonuo", Name: "诺诺", Role: "破坏", Element: "earth", Elements: []string{"earth"},
	Levels: levels, Skills: skills, BreakPower: 770,
	Resources: map[string]combat.Resource{
		"light1": {EnergyGain: .6998, ToughnessRatio: .175},
		"light2": {EnergyGain: .99, ToughnessRatio: .2499},
		"light3": {EnergyGain: 1.8, ToughnessRatio: .45},
		"light4": {EnergyGain: 1.1598, ToughnessRatio: .2916},
		"light5": {EnergyGain: 2.22, ToughnessRatio: .558},
		"heavy":  {EnergyGain: 6.75, ToughnessRatio: 1.683},
		"e":      {EnergyGain: 4.1495, ToughnessRatio: 1.0415},
		"q":      {ToughnessRatio: 1.716},
		"entry":  {EnergyGain: 3.95, ToughnessRatio: .983},
		// 引爆只替换一次命中的削韧，保留整招其他命中的资源。
		"heavyBreak": {ToughnessRatio: .9636 - .3366},
		"qBreak":     {ToughnessRatio: 3.0931 - .2145},
	},
	New: func(b combat.Build) combat.Card { return &card{levels: b.Skills} },
}
