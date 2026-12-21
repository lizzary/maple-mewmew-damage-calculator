package hajia

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/yukuai"
	"maple/kibo/factor/initial/zhuanzhu"
)

const (
	lifeStealPercent  = 7
	windMarksConsumed = 1
	overlimitHits     = 1
)

var initialCandidates = []string{
	yukuai.ID,   // 愉快
	zhuanzhu.ID, // 专注
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("哈加甩尾", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "hajia", Name: "哈加", Rarity: "2星",
	ActiveSkill: "哈加冲锋", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wind", CastDurationMS: combat.FramesMS(145),
	// 冲锋碰撞窗口为 59 帧，单目标每 150 毫秒命中一次。
	Signature: []combat.KiboHit{
		{Count: 7, Percent: []float64{232.7, 279.2, 349, 418.8, 465.4}, ToughnessRatio: 0.231},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 100, CooldownMS: 3_000, Priority: 2, GCDMS: 2_000, SelfGroup: 1, SelfMS: 4_000, PublicMS: 2_000}, // 504002
		{Frames: 160, CooldownMS: 8_000, Priority: 4, GCDMS: 2_000, SelfGroup: 1, SelfMS: 4_000, PublicMS: 2_000}, // 504004
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"野性撕咬"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.76, Attack: 0.9319, Defense: 0.9746, BreakPower: 1, Overlimit: 0.5268, CritRate: 0.2496, CritDamage: 1.5,
		EnergyPerSecond: 0.0955, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxWindDamagePercent": {1628.9, 1954.4, 2443, 2931.6, 3257.8},
		"windMarksConsumed":    {windMarksConsumed},
		"overlimitHits":        {overlimitHits},
		"lifeStealPercent":     {lifeStealPercent},
	},
}, newCard)
