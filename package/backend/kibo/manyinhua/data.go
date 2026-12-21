package manyinhua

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
	growthTickMS         = 1000
	growthPerTickPercent = 0.6
	growthCapPercent     = 24
	ticks                = 5
	tickMS               = 2_000
	shieldDurationMS     = 10_000
)

var shieldMaxHPPercent = []float64{13, 15.6, 19.5, 23.5, 26.1}

var healPerTickMaxHPPercent = []float64{1.2, 1.4, 1.7, 2.1, 2.3}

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

var jointStrike = combat.NewKiboJointStrike("蔓音冲击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "manyinhua", Name: "蔓音花", Rarity: "2星",
	ActiveSkill: "蔓音回响", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wood", CastDurationMS: combat.FramesMS(97),
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"光合叶片"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.907, Attack: 0.8717, Defense: 1.3257, BreakPower: 1, Overlimit: 0.4674, CritRate: 0.1543, CritDamage: 1.5,
		EnergyPerSecond: 0.0955, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"healPerTickMaxHPPercent": healPerTickMaxHPPercent,
		"shieldMaxHPPercent":      shieldMaxHPPercent,
		"ticks":                   {ticks},
		"tickMs":                  {tickMS},
		"shieldDurationMs":        {shieldDurationMS},
		"growthTickMs":            {growthTickMS},
		"growthPerTickPercent":    {growthPerTickPercent},
		"growthCapPercent":        {growthCapPercent},
	},
}, newCard)
