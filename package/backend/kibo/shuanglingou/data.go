package shuanglingou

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
	energyBodyPercent       = 12
	iceVulnerabilityPercent = 4.5
	durationMS              = 16_000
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

var iceDamagePercent = []float64{1550.5, 1860.5, 2325.7, 2790.8, 3100.9}

var jointStrike = combat.NewKiboJointStrike("霜灵冰击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "shuanglingou", Name: "霜灵偶", Rarity: "1星",
	ActiveSkill: "霜灵寒域", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "ice", CastDurationMS: combat.FramesMS(100),
	Signature: []combat.KiboHit{
		{Percent: iceDamagePercent, ToughnessRatio: 1.616},
	},
	JointStrikeFrames: 120, // 50011604
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 50, CooldownMS: 1_000, Response: combat.Light, SelfGroup: 50_000, SelfMS: 2_000}, // 503122
		{Frames: 50, CooldownMS: 6_000, Response: combat.E, SelfGroup: 50_000, SelfMS: 2_000},     // 503132
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"能量体"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.8681, Attack: 0.6245, Defense: 1.6516, BreakPower: 1, Overlimit: 0.4958, CritRate: 0.209, CritDamage: 1.5,
		EnergyPerSecond: 0.1574, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"iceDamagePercent":        iceDamagePercent,
		"iceVulnerabilityPercent": {iceVulnerabilityPercent},
		"iceMarks":                {1},
		"durationMs":              {durationMS},
		"energyRechargePercent":   {energyBodyPercent},
	},
}, newCard)
