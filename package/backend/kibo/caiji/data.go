package caiji

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/yonggan"
)

const (
	kiboHealMaxHPPercent = 14
	kiboAttackPercent    = 20
	durationMS           = 6_000
)

var initialCandidates = []string{
	yonggan.ID, // 勇敢
	danshi.ID,  // 胆识
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("菜菜冲击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "caiji", Name: "菜鸡", Rarity: "3星",
	ActiveSkill: "鸡飞叶跳", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "wood", CastDurationMS: combat.FramesMS(178),
	Signature: []combat.KiboHit{
		{Count: 3, Percent: []float64{121.6, 145.9, 182.4, 218.8, 243.1}, ToughnessRatio: 0.404},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"大叶植物"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.7861, Attack: 0.9697, Defense: 1.0319, BreakPower: 1, Overlimit: 0.5578, CritRate: 0.2597, CritDamage: 1.5,
		EnergyPerSecond: 0.1011, AutoEnergyRecharge: 0.0003, AttackEnergyRecharge: 0.0003,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxWoodDamagePercent": {364.8, 437.7, 547.2, 656.4, 729.3},
		"woodMarks":            {1},
		"kiboHealMaxHPPercent": {kiboHealMaxHPPercent},
		"kiboAttackPercent":    {kiboAttackPercent},
		"durationMs":           {durationMS},
	},
}, newCard)
