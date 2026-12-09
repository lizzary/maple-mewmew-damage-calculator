package falanta

import "maple/combat"

var lightStageRatio = [...]float64{48, 50, 60, 105}

// 公测 3217420：hero-loadout 的基础面板，角色 111001 的各级技能与命中资源表。
var levels = map[int]combat.Stats{
	1:   {HP: 256, Attack: 54, Defense: 3, Overlimit: 5.82, CritRate: 0.05, CritDamage: 1.5},
	10:  {HP: 439, Attack: 93, Defense: 12, Overlimit: 14.55, CritRate: 0.05, CritDamage: 1.5},
	20:  {HP: 647, Attack: 137, Defense: 23, Overlimit: 24.25, CritRate: 0.05, CritDamage: 1.5},
	30:  {HP: 909, Attack: 191, Defense: 33, Overlimit: 33.95, CritRate: 0.05, CritDamage: 1.5},
	40:  {HP: 1171, Attack: 245, Defense: 44, Overlimit: 48.5, CritRate: 0.05, CritDamage: 1.5},
	50:  {HP: 1586, Attack: 332, Defense: 63, Overlimit: 67.9, CritRate: 0.05, CritDamage: 1.5},
	60:  {HP: 2001, Attack: 419, Defense: 84, Overlimit: 87.3, CritRate: 0.05, CritDamage: 1.5},
	70:  {HP: 2419, Attack: 506, Defense: 105, Overlimit: 106.7, CritRate: 0.05, CritDamage: 1.5},
	80:  {HP: 2887, Attack: 604, Defense: 126, Overlimit: 135.8, CritRate: 0.05, CritDamage: 1.5},
	90:  {HP: 3360, Attack: 702, Defense: 147, Overlimit: 164.9, CritRate: 0.05, CritDamage: 1.5},
	100: {HP: 3780, Attack: 789, Defense: 168, Overlimit: 194, CritRate: 0.05, CritDamage: 1.5},
}

var skills = map[string][]float64{
	"light":  {263, 289, 316, 342, 368, 395, 421, 447, 473, 500, 526, 552},
	"chase1": {105, 116, 126, 137, 147, 158, 168, 179, 189, 200, 210, 221},
	"chase2": {150, 165, 180, 195, 210, 225, 240, 255, 270, 285, 300, 315},
	"chase3": {180, 198, 216, 234, 252, 270, 288, 306, 324, 342, 360, 378},
	"heavy":  {100, 110, 120, 130, 140, 150, 160, 170, 180, 190, 200, 210},
	"e":      {225, 248, 270, 293, 315, 338, 360, 383, 405, 428, 450, 473},
	"q":      {1110, 1221, 1332, 1443, 1554, 1665, 1776, 1887, 1998, 2109, 2220, 2331},
	"entry":  {185, 204, 222, 241, 259, 278, 296, 315, 333, 352, 370, 389},
}

// CN_PC_3217420 hero 111001, numeric.ranks. Each row includes the five runes of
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

var Definition = combat.Character{
	Ascensions: ascensions,
	ID:         "falanta", Name: "法兰塔", Role: "破坏", Element: "wind", Elements: []string{"wind", "thunder"},
	Levels: levels, Skills: skills, BreakPower: 770,
	Resources: map[string]combat.Resource{
		"light1": {EnergyGain: 0.6998, ToughnessRatio: 0.175},
		"light2": {EnergyGain: 1.38, ToughnessRatio: 0.3498},
		"light3": {EnergyGain: 1.65, ToughnessRatio: 0.408},
		"light4": {EnergyGain: 1.4495, ToughnessRatio: 0.3665},
		"chase1": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
		"chase2": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
		// 追击二段只有引爆接触的削韧增量已确认，基础部分暂缺；
		// 三段的四次 45% 命中合计 180%，引爆后改用 25.95% × 4 削韧。
		"chase2Break": {EnergyGain: combat.Missing, ToughnessRatio: 0.4275},
		"chase3":      {EnergyGain: 2.1196, ToughnessRatio: 0.5248},
		"chase3Break": {EnergyGain: 2.1196, ToughnessRatio: 1.038},
		"heavy":       {EnergyGain: 2.6394, ToughnessRatio: 0.6666},
		"e":           {EnergyGain: 3.36, ToughnessRatio: 0.8328},
		"q":           {EnergyGain: 0, ToughnessRatio: 2},
		"qBreak":      {EnergyGain: 0, ToughnessRatio: 3.4821},
		"entry":       {EnergyGain: 4.4093, ToughnessRatio: 1.1081},
	},
	New: func(b combat.Build) combat.Card { return &card{skillLevels: ascensions[b.Ascension].SkillLevels} },
}
