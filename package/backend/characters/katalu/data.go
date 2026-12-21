package katalu

import (
	"maple/characters/progression"
	"maple/combat"
)

// 10800501–03 轻击直连及末段恢复普攻的帧。木桩不触发受击反击。
// 17458300014190000 第 9 帧注入 108005171，3 秒后可反击，
// 17478230046490000 从反击起手再过 120 帧可接普攻。
var lightFrames = [...]int{32, 52, 62}

const (
	heavyFrames = 9 + 180 + 120
	eFrames     = 135 // 10800512
	qFrames     = 252 // 10800513
)

var qTimeStop = combat.StopMS(combat.FramesMS(189)) // 10800513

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
	"light":         progression.Percentages(107),
	"lightEarth":    progression.Percentages(40),
	"heavy":         progression.Percentages(94),
	"counterShield": {200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 200, 200},
	"e":             progression.Percentages(325),
	"vulnerability": {10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10},
	"q":             progression.Percentages(550),
	"willShield":    {400, 400, 400, 400, 400, 400, 400, 400, 400, 400, 400, 400},
	"exit":          progression.Percentages(150),
	"exitAttack":    {20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 20},
	"light1":        progression.Percentages(24),
	"light2":        progression.Percentages(48),
	"light3":        progression.Percentages(35),
}

// CN_PC_3217420 hero 108005, numeric.ranks. Each row includes the five runes of
// that rank and the promotion bonuses from completed earlier ranks.
var ascensions = []combat.Ascension{
	0:  combat.NewAscension(0, 0, 0, 0, 0, 1, 1, 1, 1),
	1:  combat.NewAscension(5, 20, 16, 5, 0, 2, 1, 1, 2),
	2:  combat.NewAscension(5, 180, 56, 11, 0, 3, 2, 1, 2),
	3:  combat.NewAscension(5, 380, 92, 15, 0, 3, 3, 2, 3),
	4:  combat.NewAscension(5, 580, 124, 23, 0, 4, 3, 3, 4),
	5:  combat.NewAscension(5, 780, 160, 32, 0, 5, 4, 4, 4),
	6:  combat.NewAscension(5, 1040, 204, 38, 0, 5, 5, 5, 5),
	7:  combat.NewAscension(5, 1220, 260, 47, 0, 5, 5, 7, 7),
	8:  combat.NewAscension(5, 1440, 320, 55, 0, 7, 7, 7, 7),
	9:  combat.NewAscension(5, 1720, 376, 70, 0, 7, 9, 7, 9),
	10: combat.NewAscension(5, 2020, 424, 86, 0, 9, 9, 9, 11),
	11: combat.NewAscension(5, 2340, 484, 102, 0, 11, 11, 9, 11),
	12: combat.NewAscension(5, 2700, 540, 121, 0, 11, 11, 11, 11),
}

var favorabilityBonus = combat.FavorabilityBonus{HP: 110, Attack: 18}

var Definition = combat.Character{
	JointStrike: combat.JointStrikeHit{BasePercent: 40, EnergyGain: 1.6699, KiboEnergyGain: 6.5, AttackFrames: 50}, // 108005125

	Favorability: favorabilityBonus,
	Tunings: []combat.Tuning{
		{Name: "弯角初露", Description: "因卡塔露技能获得的护盾，其持续时间变为永久。拥有因卡塔露技能获得的护盾时，架势破坏效率提高10%。"},
		{Name: "蹄印轻踏", Description: "拥有因卡塔露技能获得的护盾时，主控角色伤害提高10%。"},
		{Name: "尾梢颤动", Description: "防御力提高50点，能量回复增幅提高4%。", Defense: 50, Bonuses: []combat.Buff{{EnergyRecharge: .04}}},
		{Name: "耳尖微探", Description: "拥有因卡塔露技能获得的护盾时，主控角色受到的伤害降低20%。"},
		{Name: "脊背挺立", Description: "防御力提高50点，生命值提高600点。", Defense: 50, HP: 600},
		{Name: "眼眸闪亮", Description: "星鸣技提供的使敌方所受伤害提高的效果，提升至20%。星携技提供的攻击力增幅，提升至卡塔露基础防御力的40%。"},
	},
	Ascensions: ascensions,
	ID:         "katalu", Name: "卡塔露", Role: "赋予", Element: "earth", Elements: []string{"earth", "fire"},
	Levels: levels, Skills: skills, BreakPower: 375,
	Resources: map[string]combat.Resource{
		// 第三段的 108005097/128 是两击火伤，108005094 是四击地伤。重击 102/104 均为火。
		"light1":     {EnergyGain: 1.0598, KiboEnergyGain: 2 * 2.0799, ToughnessRatio: 2 * .1333, Hits: 2, Element: "fire"},
		"light2":     {EnergyGain: 1.7495, KiboEnergyGain: 5 * 1.35, ToughnessRatio: 5 * .0866, Hits: 5, Element: "fire"},
		"light3":     {EnergyGain: .34 * 2, KiboEnergyGain: 2 * 1.34, ToughnessRatio: 2 * .0861, Hits: 2, Element: "fire"},
		"lightEarth": {EnergyGain: .34 * 4, KiboEnergyGain: 4 * 1.34, ToughnessRatio: 4 * .0861, Hits: 4},
		"heavy":      {EnergyGain: 4, KiboEnergyGain: 8 * 1.95, ToughnessRatio: 8 * .125, Hits: 8, Element: "fire"},
		"e":          {EnergyGain: 6 * .3499, KiboEnergyGain: 6 * 1.35, ToughnessRatio: 6 * .0865, Hits: 6},
		"eMiddle":    {EnergyGain: 4 * .3499, KiboEnergyGain: 4 * 1.35, ToughnessRatio: 4 * .0865, Hits: 4},
		"eTail":      {EnergyGain: 3 * .3499, KiboEnergyGain: 3 * 1.35, ToughnessRatio: 3 * .0865, Hits: 3},
		"q":          {ToughnessRatio: 4 * .30, Hits: 4},
		"qTail":      {ToughnessRatio: 3 * .30, Hits: 3},
		"exit":       {EnergyGain: 2.01, KiboEnergyGain: 3 * 2.5999, ToughnessRatio: 3 * .1666, Hits: 3},
	},
	New: func(b combat.Build) combat.Card {
		return &card{tuning: b.Tuning, levels: ascensions[b.Ascension].SkillLevels}
	},
}
