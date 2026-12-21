package heibaiwuan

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
	baseCritDamagePercent = 1.5
	teamCritRatePercent   = 9.5
)

var critDamageCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var perUnit = []float64{0.857, 1.071, 1.4, 1.714, 1.929}

const buffDurationMS = 16000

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

var jointStrike = combat.NewKiboJointStrike("无安之力", 50,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "heibaiwuan", Name: "黑白无安", Rarity: "4星",
	ActiveSkill: "摄灵领域", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "dark", CastDurationMS: combat.FramesMS(155),
	// 摄灵领域复用其他奇波的动作。伤害和削韧取黑白无安自身的五档覆盖及命中元素。
	Signature: []combat.KiboHit{
		{Name: "摄灵领域·领域", Count: 5, Percent: []float64{14.5, 17.4, 21.8, 26.1, 29}, ToughnessRatio: 0.259},
		{Name: "摄灵领域·终击", Percent: []float64{16, 19.2, 24, 28.8, 32}, ToughnessRatio: 0.323},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 129, CooldownMS: 16_000, Priority: 4, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000}, // 509005
		{Frames: 124, CooldownMS: 8_000, Priority: 3, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000},  // 509002
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"幽火"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.0347, Attack: 0.8773, Defense: 1.8087, BreakPower: 1.5, Overlimit: 0.5224, CritRate: 0.1668, CritDamage: 1.5,
		EnergyPerSecond: 0.1468, AutoEnergyRecharge: 0.0008, AttackEnergyRecharge: 0.0008,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxDomainDamagePercent":              {88.5, 106.2, 133, 159.3, 177},
		"baseCritDamagePercent":               {baseCritDamagePercent},
		"extraCritDamagePer10CritRatePercent": perUnit,
		"extraCritDamageCapPercent":           critDamageCapPercent, // 沿用图鉴字段名，数值包含基础 1.5%。
		"teamCritRatePercent":                 {teamCritRatePercent},
		"darkMarks":                           {1},
	},
}, newCard)
