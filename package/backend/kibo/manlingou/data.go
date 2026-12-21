package manlingou

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/buqubunao"
	"maple/kibo/factor/initial/jianren"
)

const (
	energyBodyPercent = 12
	hits              = 3
	woodMarksConsumed = 1
	bindDurationMS    = 3_000
)

var initialCandidates = []string{
	jianren.ID,   // 坚韧
	buqubunao.ID, // 不屈不挠
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var woodDamagePerHitPercent = []float64{315.4, 378.5, 473.1, 567.7, 630.8}

// 蔓灵木球在第 35 帧发射，忽略飞行时间。
var jointStrike = combat.NewKiboJointStrike("蔓灵木球", 40,
	combat.KiboHit{Frame: 35, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "manlingou", Name: "蔓灵偶", Rarity: "1星",
	ActiveSkill: "繁生枝蔓", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wood", CastDurationMS: combat.FramesMS(150),
	Signature: []combat.KiboHit{
		{Count: hits, Percent: woodDamagePerHitPercent, ToughnessRatio: 0.539},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"能量体"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.0652, Attack: 0.6245, Defense: 1.3212, BreakPower: 1, Overlimit: 0.4958, CritRate: 0.209, CritDamage: 1.5,
		EnergyPerSecond: 0.0899, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"woodDamagePerHitPercent": woodDamagePerHitPercent,
		"hits":                    {hits},
		"woodMarksConsumed":       {woodMarksConsumed},
		"bindDurationMs":          {bindDurationMS},
		"energyRechargePercent":   {energyBodyPercent},
	},
}, newCard)
