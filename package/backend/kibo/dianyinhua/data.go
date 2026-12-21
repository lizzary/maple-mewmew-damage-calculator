package dianyinhua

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
	flowerOverlimitPercent   = 13
	flowerCritDamagePercent  = -10
	baseThunderDamagePercent = 1.5
	maxStacks                = 3 // 500166010
	thunderMarks             = 1
	durationMS               = 16_000
)

var extraThunderDamageCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var extraThunderDamagePer100OverlimitPercent = []float64{0.4, 0.5, 0.6533, 0.8, 0.9}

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

var jointStrike = combat.NewKiboJointStrike("电音突击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "dianyinhua", Name: "电音花", Rarity: "2星",
	ActiveSkill: "雷音乐章", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "thunder", CastDurationMS: combat.FramesMS(110),
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"花灵"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.9887, Attack: 0.8115, Defense: 1.5988, BreakPower: 1, Overlimit: 0.4674, CritRate: 0.1543, CritDamage: 1.5,
		EnergyPerSecond: 0.1672, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"baseThunderDamagePercent":                 {baseThunderDamagePercent},
		"extraThunderDamagePer100OverlimitPercent": extraThunderDamagePer100OverlimitPercent,
		"extraThunderDamageCapPercent":             extraThunderDamageCapPercent,
		"thunderMarks":                             {thunderMarks},
		"durationMs":                               {durationMS},
		"kiboCritDamagePercent":                    {flowerCritDamagePercent},
		"overlimitPercent":                         {flowerOverlimitPercent},
	},
}, newCard)
