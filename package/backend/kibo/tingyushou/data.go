package tingyushou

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
	vulnerabilityPercent = 4
	affinityPercent      = 7
	durationMS           = 16000
)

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

var thunderDashDamagePercent = []float64{115.1, 138.1, 172.7, 207.2, 230.2}

var jointStrike = combat.NewKiboJointStrike("霆羽冲击", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "tingyushou", Name: "霆羽兽", Rarity: "5星",
	ActiveSkill: "雷霆闪击", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "thunder", CastDurationMS: combat.FramesMS(247),
	Signature: []combat.KiboHit{
		{Name: "雷霆闪击·冲刺", Count: 3, Percent: thunderDashDamagePercent, ToughnessRatio: 0.162},
		{Name: "雷霆闪击·雷击", Percent: []float64{230.2, 276.3, 345.3, 414.4, 460.4}, ToughnessRatio: 0.323},
		{Name: "雷霆闪击·雷击", Count: 3, Percent: []float64{191.9, 230.2, 287.8, 345.3, 383.7}, ToughnessRatio: 0.269},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 90, CooldownMS: 4_000, Priority: 1, GCDMS: 2_000, SelfGroup: 1, SelfMS: 1_600, PublicMS: 2_000},                             // 507041
		{Frames: 140, CooldownMS: 17_000, InitialCooldownMS: 8_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 6_800, PublicMS: 2_000}, // 507043
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"元素亲和"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.7931, Attack: 1.2705, Defense: 1.2384, BreakPower: 1, Overlimit: 0.5499, CritRate: 0.3156, CritDamage: 1.5,
		EnergyPerSecond: 0.1967, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"thunderDashDamagePercent":            thunderDashDamagePercent,
		"dashCount":                           {3},
		"maxThunderChannelDamagePercent":      {805.9, 966.9, 1208.7, 1450.3, 1611.5},
		"vulnerabilityPercent":                {vulnerabilityPercent},
		"thunderMarks":                        {1},
		"kiboElementalDamagePercent":          {affinityPercent},
		"kiboElementalDamageReductionPercent": {affinityPercent},
	},
}, newCard)
