package yinbawa

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/laladui"
	"maple/kibo/factor/initial/xietiao"
)

const (
	performerAttackPercent = 2
	performerDurationMS    = 24_000
	performerMaxStacks     = 2
	songTicks              = 5
	songIntervalMS         = 1000
)

// 二级文案显示 1%，逐级战斗覆盖表换算为每跳 0.1 点。
var energyPercent = []float64{0.8, 0.1, 1.2, 1.4, 1.6}

var healPercent = []float64{0.2, 0.3, 0.3, 0.4, 0.5}

var finalHealPercent = []float64{0.5, 0.6, 0.7, 0.9, 1}

var initialCandidates = []string{
	laladui.ID, // 啦啦队
	xietiao.ID, // 协调
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("音霸跃", 40,
	combat.KiboHit{Frame: 40, Element: "thunder", Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "yinbawa", Name: "音霸蛙", Rarity: "4星",
	ActiveSkill: "风暴音域", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wind", KiboSecondary: "thunder", CastDurationMS: combat.FramesMS(410),
	// 风暴音域只治疗、回能和加印。音霸跃按合击命中元素结算雷伤。
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 99, CooldownMS: 17_000, Priority: 2, GCDMS: 2_000, SelfGroup: 3, SelfMS: 17_000, PublicMS: 2_000}, // 504032
		{Frames: 90, CooldownMS: 4_000, Priority: 1, GCDMS: 2_000, SelfGroup: 1, SelfMS: 1_600, PublicMS: 2_000},   // 507041
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"演奏家"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.0347, Attack: 0.8773, Defense: 1.667, BreakPower: 1, Overlimit: 0.5224, CritRate: 0.1668, CritDamage: 1.5,
		EnergyPerSecond: 0.3071, AutoEnergyRecharge: 0.0008, AttackEnergyRecharge: 0.0008,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"windEnergyPercentPerTick": energyPercent,
		"healPercentPerTick":       healPercent,
		"finalHealPercent":         finalHealPercent,
		"performerAttackPercent":   {performerAttackPercent},
		"performerMaxStacks":       {performerMaxStacks},
		"performerDurationMs":      {performerDurationMS},
	},
}, newCard)
