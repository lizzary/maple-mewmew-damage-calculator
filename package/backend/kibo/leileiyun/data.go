package leileiyun

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/kailang"
	"maple/kibo/factor/initial/kaixinguo"
)

const (
	baseThunderVulnerabilityPercent = 1.5
	tickMS                          = 4_000
	maxTicks                        = 5
	durationMS                      = 16_000
	critDamagePercent               = 22
)

var extraThunderVulnerabilityCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var extraThunderVulnerabilityPer100AttackPercent = []float64{0.2308, 0.2885, 0.3769, 0.4615, 0.5192}

var initialCandidates = []string{
	kaixinguo.ID, // 开心果
	kailang.ID,   // 开朗
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("雷云打击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var thunderDamagePerTickPercent = []float64{387.6, 465.1, 581.4, 697.7, 775.2}

var Definition = combat.NewKibo(combat.Gear{
	ID: "leileiyun", Name: "雷雷云", Rarity: "3星",
	ActiveSkill: "雷云种子", CooldownMS: 30_000, JointStrike: jointStrike,
	KiboElement: "thunder", CastDurationMS: combat.FramesMS(145),
	// 种子附着时立即落雷，随后每 4 秒一次。五次雷击均在收招时结算，不削韧。
	Signature: []combat.KiboHit{
		{Count: maxTicks, Percent: thunderDamagePerTickPercent},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 135, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 4_000, PublicMS: 2_000}, // 507042
		{Frames: 135, CooldownMS: 14_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 5_600, PublicMS: 2_000}, // 507052
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"蓄变电芯"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.0817, Attack: 0.552, Defense: 2.3538, BreakPower: 1, Overlimit: 0.4949, CritRate: 0.1275, CritDamage: 1.5,
		EnergyPerSecond: 0.1771, AutoEnergyRecharge: 0.0008, AttackEnergyRecharge: 0.0008,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"thunderDamagePerTickPercent":                  thunderDamagePerTickPercent,
		"baseThunderVulnerabilityPercent":              {baseThunderVulnerabilityPercent},
		"extraThunderVulnerabilityPer100AttackPercent": extraThunderVulnerabilityPer100AttackPercent,
		"extraThunderVulnerabilityCapPercent":          extraThunderVulnerabilityCapPercent,
		"tickMs":                                       {tickMS},
		"maxTicks":                                     {maxTicks},
		"durationMs":                                   {durationMS},
		"critDamagePercent":                            {critDamagePercent},
	},
}, newCard)
