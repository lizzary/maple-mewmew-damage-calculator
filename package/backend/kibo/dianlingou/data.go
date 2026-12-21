package dianlingou

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/jiejian"
	"maple/kibo/factor/initial/lingli"
)

const (
	energyBodyPercent    = 12
	maxHits              = 8
	thunderMarksConsumed = 1
	shockStacks          = 10
	paralysisIntervalMS  = 3_000
	paralysisDurationMS  = 9_000
)

var initialCandidates = []string{
	lingli.ID,  // 凌厉
	jiejian.ID, // 节俭
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var thunderDamagePerHitPercent = []float64{223.6, 268.3, 335.4, 402.4, 447.2}

var jointStrike = combat.NewKiboJointStrike("电灵雷击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "dianlingou", Name: "电灵偶", Rarity: "1星",
	ActiveSkill: "惊骇雷环", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "thunder", CastDurationMS: combat.FramesMS(240),
	Signature: []combat.KiboHit{
		{Count: maxHits, Percent: thunderDamagePerHitPercent, ToughnessRatio: 0.404},
	},
	JointStrikeFrames: 98, // 50017504
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 60, CooldownMS: 1_000, Response: combat.Light}, // 507082
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"能量体"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.734, Attack: 0.8941, Defense: 0.9173, BreakPower: 1, Overlimit: 0.4958, CritRate: 0.2395, CritDamage: 1.5,
		EnergyPerSecond: 0.0899, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"thunderDamagePerHitPercent": thunderDamagePerHitPercent,
		"maxHits":                    {maxHits},
		"thunderMarksConsumed":       {thunderMarksConsumed},
		"shockStacks":                {shockStacks},
		"paralysisIntervalMs":        {paralysisIntervalMS},
		"paralysisDurationMs":        {paralysisDurationMS},
		"energyRechargePercent":      {energyBodyPercent},
	},
}, newCard)
