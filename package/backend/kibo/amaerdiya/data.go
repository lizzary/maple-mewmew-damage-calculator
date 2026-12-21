package amaerdiya

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/qinjinziran"
)

const (
	durationMS        = 16_000
	baseDamagePercent = 2.7
	wavePercent       = 0.7
	waveCapPercent    = 7
	waveDurationMS    = 5000
)

var extraDamageCap = []float64{13.5, 16.2, 20.3, 24.3, 27}

var extraDamagePer1000HPPercent = []float64{0.309, 0.386, 0.503, 0.617, 0.694}

var healKiboMaxHPPercent = []float64{3.5, 4.2, 5.3, 6.3, 7}

var initialCandidates = []string{
	qinjinziran.ID, // 亲近自然
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("辉光急流", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "amaerdiya", Name: "阿玛尔蒂亚", Rarity: "8星",
	ActiveSkill: "辉光甘泉", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "water", KiboSecondary: "light", CastDurationMS: combat.FramesMS(160),
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"层浪", "远古血脉"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.4471, Attack: 0.6294, Defense: 2.2297, BreakPower: 1, Overlimit: 0.594, CritRate: 0.1454, CritDamage: 1.5,
		EnergyPerSecond: 0.1669, AutoEnergyRecharge: 0.0008, AttackEnergyRecharge: 0.0008,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"baseDamagePercent":           {baseDamagePercent},
		"durationMs":                  {durationMS},
		"extraDamagePer1000HPPercent": extraDamagePer1000HPPercent,
		"extraDamageCapPercent":       extraDamageCap,
		"healKiboMaxHPPercent":        healKiboMaxHPPercent,
		"wavesDamagePercentPerHit":    {wavePercent},
		"wavesDurationMs":             {waveDurationMS},
		"wavesDamageCapPercent":       {waveCapPercent},
	},
}, newCard)
