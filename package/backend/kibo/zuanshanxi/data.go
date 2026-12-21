package zuanshanxi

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
	baseDefensePercent = 3.6
	defenseDurationMS  = 16_000
	tauntDurationMS    = 8_000
	hpThresholdPercent = 80
	reductionPercent   = 60
	hitCount           = 4
)

var extraDefenseCap = []float64{18, 21.6, 27, 32.4, 36}

var defensePer1000HPPercent = []float64{0.411, 0.514, 0.669, 0.823, 0.926}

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

var damagePercent = []float64{261.3, 313.6, 392, 470.4, 522.7}

var jointStrike = combat.NewKiboJointStrike("钻山重击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "zuanshanxi", Name: "钻山蜥", Rarity: "4星",
	ActiveSkill: "钻山猛击", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "earth", CastDurationMS: combat.FramesMS(248),
	Signature: []combat.KiboHit{
		{Count: hitCount, Percent: damagePercent, ToughnessRatio: 0.303},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 96, CooldownMS: 4_000, Priority: 1, GCDMS: 2_000, SelfGroup: 1, SelfMS: 4_000, PublicMS: 2_000},    // 506081
		{Frames: 106, CooldownMS: 17_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 17_000, PublicMS: 2_000}, // 506033
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"积层角质"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.0739, Attack: 0.5735, Defense: 2.3102, BreakPower: 1, Overlimit: 0.5224, CritRate: 0.1325, CritDamage: 1.5,
		EnergyPerSecond: 0.1067, AutoEnergyRecharge: 0.0003, AttackEnergyRecharge: 0.0003,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"earthDamagePercentPerHit":   damagePercent,
		"hits":                       {hitCount},
		"baseDefensePercent":         {baseDefensePercent},
		"defensePer1000HPPercent":    defensePer1000HPPercent,
		"extraDefenseCapPercent":     extraDefenseCap,
		"selfDamageReductionPercent": {reductionPercent},
		"selfHPThresholdPercent":     {hpThresholdPercent},
	},
}, newCard)
