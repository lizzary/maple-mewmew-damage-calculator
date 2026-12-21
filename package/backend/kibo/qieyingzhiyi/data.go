package qieyingzhiyi

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/sijierdong"
)

const (
	clawHits               = 6
	lifeStealPercent       = 7
	woundCritDamagePercent = 22
	woundDurationMS        = 30_000
	woundPercent           = 2
	woundMaxStacks         = 3
	diveHealPercent        = 100
)

const baseCritRatePercent = 1.5

var extraCritCap = []float64{7.5, 9, 11.3, 13.5, 15}

const diveName = "暗影爪袭·俯冲"

var perUnit = []float64{0.2308, 0.2885, 0.3769, 0.4615, 0.5192}

const buffDurationMS = 16000

var initialCandidates = []string{
	sijierdong.ID, // 伺机而动
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("怯影打击", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "qieyingzhiyi", Name: "怯影之翼", Rarity: "6星",
	ActiveSkill: "暗影爪袭", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "dark", KiboSecondary: "wind", CastDurationMS: combat.FramesMS(453),
	Signature: []combat.KiboHit{
		{Name: "暗影爪袭·爪击", Count: clawHits, Percent: []float64{83.6, 100.3, 125.4, 150.5, 167.2}, ToughnessRatio: 0.135},
		{Name: diveName, Count: 4, Percent: []float64{125.4, 150.5, 188.1, 225.7, 250.8}, ToughnessRatio: 0.202},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 124, CooldownMS: 8_000, Priority: 3, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000},               // 509002
		{Frames: 244, CooldownMS: 17_000, Priority: 5, GCDMS: 2_000, SelfGroup: 3, SelfMS: 17_000, PublicMS: 2_000}, // 504053
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"影舞", "野性撕咬"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.6078, Attack: 1.4666, Defense: 0.5343, BreakPower: 1, Overlimit: 0.657, CritRate: 0.4408, CritDamage: 1.5,
		EnergyPerSecond: 0.1191, AutoEnergyRecharge: 0.0007, AttackEnergyRecharge: 0.0007,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"woundDurationMs":                  {woundDurationMS},
		"baseCritRatePercent":              {baseCritRatePercent},
		"extraCritRatePer100AttackPercent": perUnit,
		"extraCritRateCapPercent":          extraCritCap,
		"clawDamagePercent":                {501.6, 601.8, 752.4, 903, 1003.2},
		"diveDamagePercent":                {501.6, 602, 752.4, 902.8, 1003.2},
		"selfHealAttackPercent":            {diveHealPercent},
		"woundDamagePerSecondPercent":      {woundPercent},
		"woundCritDamagePercent":           {woundCritDamagePercent},
		"selfLifestealPercent":             {lifeStealPercent},
	},
}, newCard)
