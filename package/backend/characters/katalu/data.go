package katalu

import "maple/combat"

// 公测客户端 3217420，角色 108005。轻击逐段倍率由各段原生伤害与命中数合计。
var levels = map[int]combat.Stats{
	1:   {HP: 244, Attack: 42, Defense: 3, Overlimit: 6.84, CritRate: .05, CritDamage: 1.5},
	10:  {HP: 420, Attack: 73, Defense: 12, Overlimit: 17.1, CritRate: .05, CritDamage: 1.5},
	20:  {HP: 619, Attack: 107, Defense: 23, Overlimit: 28.5, CritRate: .05, CritDamage: 1.5},
	30:  {HP: 869, Attack: 149, Defense: 34, Overlimit: 39.9, CritRate: .05, CritDamage: 1.5},
	40:  {HP: 1120, Attack: 192, Defense: 45, Overlimit: 57, CritRate: .05, CritDamage: 1.5},
	50:  {HP: 1516, Attack: 260, Defense: 64, Overlimit: 79.8, CritRate: .05, CritDamage: 1.5},
	60:  {HP: 1913, Attack: 328, Defense: 85, Overlimit: 102.6, CritRate: .05, CritDamage: 1.5},
	70:  {HP: 2312, Attack: 396, Defense: 107, Overlimit: 125.4, CritRate: .05, CritDamage: 1.5},
	80:  {HP: 2760, Attack: 473, Defense: 128, Overlimit: 159.6, CritRate: .05, CritDamage: 1.5},
	90:  {HP: 3212, Attack: 550, Defense: 150, Overlimit: 193.8, CritRate: .05, CritDamage: 1.5},
	100: {HP: 3614, Attack: 618, Defense: 171, Overlimit: 228, CritRate: .05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":         {107, 118, 128, 139, 150, 161, 171, 182, 193, 203, 214, 225},
	"lightEarth":    {40, 44, 48, 52, 56, 60, 64, 68, 72, 76, 80, 84},
	"heavy":         {94, 103, 113, 122, 132, 141, 150, 160, 169, 179, 188, 197},
	"counterShield": {200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 200},
	"e":             {325, 358, 390, 423, 455, 488, 520, 553, 585, 618, 650, 683},
	"vulnerability": {10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10},
	"q":             {550, 605, 660, 715, 770, 825, 880, 935, 990, 1045, 1100, 1155},
	"willShield":    {400, 400, 400, 400, 400, 400, 400, 400, 400, 400, 400, 400},
	"exit":          {150, 165, 180, 195, 210, 225, 240, 255, 270, 285, 300, 315},
	"exitAttack":    {20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20},
	"light1":        {24, 26.4, 28.8, 31.2, 33.6, 36, 38.4, 40.8, 43.2, 45.6, 48, 50.4},
	"light2":        {48, 52.8, 57.6, 62.4, 67.2, 72, 76.8, 81.6, 86.4, 91.2, 96, 100.8},
	"light3":        {35, 38.5, 42, 45.5, 49, 52.5, 56, 59.5, 63, 66.5, 70, 73.5},
}

var Definition = combat.Character{
	ID: "katalu", Name: "卡塔露", Role: "赋予", Element: "earth", Elements: []string{"earth", "fire"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		"light1": {EnergyGain: 1.0598, ToughnessRatio: .2666},
		"light2": {EnergyGain: 1.7495, ToughnessRatio: .433},
		"light3": {EnergyGain: 2.04, ToughnessRatio: .5166},
		"heavy":  {EnergyGain: 4, ToughnessRatio: 1},
		"e":      {EnergyGain: 4.5487, ToughnessRatio: 1.1245},
		"q":      {ToughnessRatio: 2.1},
		"exit":   {EnergyGain: 2.01, ToughnessRatio: .4998},
	},
	New: func(b combat.Build) combat.Card { return &card{levels: b.Skills} },
}
