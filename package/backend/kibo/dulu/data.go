package dulu

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/congrong"
	"maple/kibo/factor/initial/jiejian"
)

const lifeStealPercent = 7

var initialCandidates = []string{
	jiejian.ID,  // 节俭
	congrong.ID, // 从容
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("嘟噜一怒", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "dulu", Name: "嘟噜", Rarity: "1星",
	ActiveSkill: "一地嘟噜毛", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "earth", CastDurationMS: combat.FramesMS(80),
	Signature: []combat.KiboHit{
		{Count: 3, Percent: []float64{407.2, 488.6, 610.8, 733, 814.4}, ToughnessRatio: 0.539},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 90, CooldownMS: 5_000, Priority: 3, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000}, // 506004
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"野性撕咬"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.734, Attack: 0.8941, Defense: 0.9173, BreakPower: 1, Overlimit: 0.4958, CritRate: 0.2395, CritDamage: 1.5,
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
		"maxEarthDamagePercent": {1221.6, 1465.8, 1832.4, 2199, 2443.2},
		"lifeStealPercent":      {lifeStealPercent},
	},
}, newCard)
