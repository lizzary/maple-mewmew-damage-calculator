package lilidawang

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/buqubunao"
	"maple/kibo/factor/initial/jianren"
)

const (
	seeds                 = 5
	ripenMS               = 5_000
	traitHealMaxHPPercent = 15
	critRatePercent       = 4
	traitDurationMS       = 5_000
)

var ripeEnergyPercent = []float64{2, 2.4, 3, 3.6, 4}

var ripeHealMaxHPPercent = []float64{0.9, 1.1, 1.4, 1.7, 1.9}

var initialCandidates = []string{
	jianren.ID,   // 坚韧
	buqubunao.ID, // 不屈不挠
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

var jointStrike = combat.NewKiboJointStrike("大王重击", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "lilidawang", Name: "粒粒大王", Rarity: "5星",
	ActiveSkill: "播种季节", CooldownMS: 30_000, JointStrike: jointStrike,
	KiboElement: "wood", KiboSecondary: "earth", CastDurationMS: combat.FramesMS(275),
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 265, CooldownMS: 17_000, Priority: 3, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000},              // 505032
		{Frames: 101, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 10_000, PublicMS: 2_000}, // 506022
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"振奋谷粒"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.3335, Attack: 0.6625, Defense: 1.9498, BreakPower: 1, Overlimit: 0.5499, CritRate: 0.1374, CritDamage: 1.5,
		EnergyPerSecond: 0.5343, AutoEnergyRecharge: 0.0008, AttackEnergyRecharge: 0.0008,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"unripeEnergyPercent":    {1, 1.2, 1.5, 1.8, 2},
		"unripeHealMaxHPPercent": {0.7, 0.9, 1.1, 1.3, 1.4},
		"ripeEnergyPercent":      ripeEnergyPercent,
		"ripeHealMaxHPPercent":   ripeHealMaxHPPercent,
		"seeds":                  {seeds},
		"ripenMs":                {ripenMS},
		"traitHealMaxHPPercent":  {traitHealMaxHPPercent},
		"critRatePercent":        {critRatePercent},
		"traitDurationMs":        {traitDurationMS},
	},
}, newCard)
