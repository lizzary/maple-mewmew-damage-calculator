package rongrongyun

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/boai"
	"maple/kibo/factor/initial/wenrou"
)

const (
	warmthPercent    = 14
	tickMS           = 1_500
	moveSpeedPercent = 10
	ticks            = 3
	durationMS       = 16_000
)

var healPerTickMaxHPPercent = []float64{2.4, 2.8, 3.6, 4.3, 4.7}

var initialCandidates = []string{
	wenrou.ID, // 温柔
	boai.ID,   // 博爱
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

var jointStrike = combat.NewKiboJointStrike("绒云冲击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "rongrongyun", Name: "绒绒云", Rarity: "4星",
	ActiveSkill: "风绒守护", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wind", KiboSecondary: "wood", CastDurationMS: combat.FramesMS(226),
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 244, CooldownMS: 17_000, Priority: 5, GCDMS: 2_000, SelfGroup: 3, SelfMS: 17_000, PublicMS: 2_000}, // 504053
		{Frames: 125, CooldownMS: 4_000, Priority: 1, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000},               // 505061
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"暖绒绒"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.3357, Attack: 0.6386, Defense: 1.9177, BreakPower: 1, Overlimit: 0.5224, CritRate: 0.1325, CritDamage: 1.5,
		EnergyPerSecond: 0.1869, AutoEnergyRecharge: 0.0008, AttackEnergyRecharge: 0.0008,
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
		"moveSpeedPercent":        {moveSpeedPercent},
		"tickMs":                  {tickMS},
		"ticks":                   {ticks},
		"durationMs":              {durationMS},
		"healingReceivedPercent":  {warmthPercent},
	},
}, newCard)
