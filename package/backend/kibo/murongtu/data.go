package murongtu

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/kailang"
	"maple/kibo/factor/initial/kaixinguo"
)

const (
	warmthPercent = 14
	ticks         = 5
	tickMS        = 1_000
)

var healPerTickAttackPercent = []float64{16.3, 19.5, 24.4, 29.3, 32.6}

var initialCandidates = []string{
	kaixinguo.ID, // 开心果
	kailang.ID,   // 开朗
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

var jointStrike = combat.NewKiboJointStrike("绒兔撞击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "murongtu", Name: "目绒兔", Rarity: "3星",
	ActiveSkill: "紧急治疗", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "light", CastDurationMS: combat.FramesMS(86),
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"暖绒绒"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.0483, Attack: 0.5188, Defense: 1.2845, BreakPower: 1, Overlimit: 0.3849, CritRate: 0.1076, CritDamage: 1.5,
		EnergyPerSecond: 0.0786, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"healPerTickAttackPercent": healPerTickAttackPercent,
		"healingReceivedPercent":   {warmthPercent},
		"ticks":                    {ticks},
		"tickMs":                   {tickMS},
	},
}, newCard)
