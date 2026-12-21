package tiezongbazhu

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/wenjian"
	"maple/kibo/factor/initial/xingdongpai"
)

const (
	baseThunderPercent = 2.1
	elementalPercent   = 14
	durationMS         = 16000
)

var extraThunderCap = []float64{10.5, 12.6, 15.8, 18.9, 21}

var perUnit = []float64{0.56, 0.7, 0.9133, 1.12, 1.26}

var initialCandidates = []string{
	wenjian.ID,     // 稳健
	xingdongpai.ID, // 行动派
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var thunderBoltDamagePercent = []float64{232, 278.3, 347.9, 417.5, 463.9}

var jointStrike = combat.NewKiboJointStrike("铁鬃獠牙", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "tiezongbazhu", Name: "铁鬃霸主", Rarity: "5星",
	ActiveSkill: "霸主奔袭", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "thunder", KiboSecondary: "earth", CastDurationMS: combat.FramesMS(195),
	Signature: []combat.KiboHit{
		{Name: "霸主奔袭·雷电", Percent: thunderBoltDamagePercent, ToughnessRatio: 0.202},
		{Name: "霸主奔袭·冲刺", Count: 5, Percent: thunderBoltDamagePercent, ToughnessRatio: 0.202},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 190, CooldownMS: 17_000, InitialCooldownMS: 8_000, Priority: 3, GCDMS: 2_000, SelfGroup: 3, SelfMS: 6_800, PublicMS: 2_000}, // 507033
		{Frames: 135, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 4_000, PublicMS: 2_000},                           // 507042
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"元素之角"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.7893, Attack: 1.2889, Defense: 0.7482, BreakPower: 1.5, Overlimit: 0.9173, CritRate: 0.275, CritDamage: 1.5,
		EnergyPerSecond: 0.1577, AutoEnergyRecharge: 0.0006, AttackEnergyRecharge: 0.0006,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"thunderBoltDamagePercent":                 thunderBoltDamagePercent,
		"maxThunderChargeDamagePercent":            {1160, 1391.5, 1739.5, 2087.5, 2319.5},
		"baseThunderDamagePercent":                 {baseThunderPercent},
		"extraThunderDamagePer100OverlimitPercent": perUnit,
		"extraThunderDamageCapPercent":             extraThunderCap,
		"kiboElementalDamagePercent":               {elementalPercent},
	},
}, newCard)
