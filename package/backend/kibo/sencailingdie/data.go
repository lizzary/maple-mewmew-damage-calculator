package sencailingdie

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/ruibukedang"
)

const (
	baseOverlimitPercent = 2.7
	overlimitDurationMS  = 16000
	attackPerStack       = 1.7
	maxStacks            = 6
	attackDurationMS     = 30000
	entryBonusPercent    = 14
	entryDurationMS      = 16000
)

var extraOverlimitCap = []float64{13.5, 16.2, 20.3, 24.3, 27}

var perUnit = []float64{0.72, 0.9, 1.1733, 1.44, 1.62}

var initialCandidates = []string{
	ruibukedang.ID, // 锐不可当
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("灵蝶舞", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "sencailingdie", Name: "森彩灵蝶", Rarity: "6星",
	ActiveSkill: "幻惑之风", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wind", KiboSecondary: "light", CastDurationMS: combat.FramesMS(168),
	// 两股幻惑之风各命中四次。
	Signature: []combat.KiboHit{
		{Count: 8, Percent: []float64{232.7, 279.2, 349, 418.8, 465.4}, ToughnessRatio: 0.202},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 110, CooldownMS: 26_000, Priority: 2, GCDMS: 2_000, SelfGroup: 4, SelfMS: 26_000, PublicMS: 2_000}, // 504033
		{Frames: 90, CooldownMS: 10_000, Priority: 1, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000},               // 508022
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"机灵可爱", "活性磷粉"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.131, Attack: 0.9497, Defense: 1.9938, BreakPower: 1.5, Overlimit: 0.583, CritRate: 0.1806, CritDamage: 1.5,
		EnergyPerSecond: 0.2086, AutoEnergyRecharge: 0.0007, AttackEnergyRecharge: 0.0007,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"baseOverlimitPercent":            {baseOverlimitPercent},
		"extraOverlimitPer100Percent":     perUnit,
		"extraOverlimitCapPercent":        extraOverlimitCap,
		"maxWindDamagePercent":            {1861.6, 2233.6, 2792, 3350.4, 3723.2},
		"attackPercentPerStack":           {attackPerStack},
		"kiboEntryAttackPercent":          {entryBonusPercent},
		"kiboEntryBreakEfficiencyPercent": {entryBonusPercent},
		"kiboEntryDurationSeconds":        {entryDurationMS / 1000},
	},
}, newCard)
