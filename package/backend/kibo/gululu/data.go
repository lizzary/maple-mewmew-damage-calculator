package gululu

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/congrong"
	"maple/kibo/factor/initial/jiejian"
)

const (
	slowPercent                  = 10
	baseDarkVulnerabilityPercent = 1.5
	hits                         = 3
	slowDurationMS               = 5_000
	durationMS                   = 16_000
	darkDamagePercent            = 14
	traitDurationMS              = 15_000
)

var extraDarkVulnerabilityCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var extraDarkVulnerabilityPer100AttackPercent = []float64{0.2308, 0.2885, 0.3769, 0.4615, 0.5192}

var initialCandidates = []string{
	jiejian.ID,  // 节俭
	congrong.ID, // 从容
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("菇噜头槌", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var darkDamagePerHitPercent = []float64{246.6, 296, 370, 444, 493.3}

var Definition = combat.NewKibo(combat.Gear{
	ID: "gululu", Name: "菇噜噜", Rarity: "1星",
	ActiveSkill: "菇噜噜噜", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "dark", CastDurationMS: combat.FramesMS(75),
	Signature: []combat.KiboHit{
		{Count: hits, Percent: darkDamagePerHitPercent, ToughnessRatio: 0.404},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 119, CooldownMS: 3_000, Priority: 2, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000}, // 509001
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"幽暗氛围"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.8024, Attack: 0.6469, Defense: 1.1423, BreakPower: 1, Overlimit: 0.3299, CritRate: 0.123, CritDamage: 1.5,
		EnergyPerSecond: 0.0927, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"darkDamagePerHitPercent":                   darkDamagePerHitPercent,
		"slowPercent":                               {slowPercent},
		"baseDarkVulnerabilityPercent":              {baseDarkVulnerabilityPercent},
		"extraDarkVulnerabilityPer100AttackPercent": extraDarkVulnerabilityPer100AttackPercent,
		"extraDarkVulnerabilityCapPercent":          extraDarkVulnerabilityCapPercent,
		"hits":                                      {hits},
		"slowDurationMs":                            {slowDurationMS},
		"durationMs":                                {durationMS},
		"darkDamagePercent":                         {darkDamagePercent},
		"traitDurationMs":                           {traitDurationMS},
	},
}, newCard)
