package zhongyanti

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/wenjian"
	"maple/kibo/factor/initial/xingdongpai"
)

const (
	earthBreakTakenPercent     = 25
	durationMS                 = 16_000
	kiboBreakEfficiencyPercent = 30
	traitDurationMS            = 5_000
)

var initialCandidates = []string{
	xingdongpai.ID, // 行动派
	wenjian.ID,     // 稳健
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("重岩突击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "zhongyanti", Name: "重岩蹄", Rarity: "4星",
	ActiveSkill: "震袭连踏", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "earth", CastDurationMS: combat.FramesMS(100),
	Signature: []combat.KiboHit{
		{Count: 3, Percent: []float64{325.4, 390.5, 488.1, 585.7, 650.8}, ToughnessRatio: 0.359},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 101, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 10_000, PublicMS: 2_000}, // 506022
		{Frames: 101, CooldownMS: 10_000, Priority: 2, GCDMS: 2_000, SelfGroup: 2, SelfMS: 10_000, PublicMS: 2_000}, // 506082
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"铁蹄"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.0041, Attack: 0.7037, Defense: 1.7869, BreakPower: 1, Overlimit: 0.5888, CritRate: 0.2355, CritDamage: 1.5,
		EnergyPerSecond: 0.1067, AutoEnergyRecharge: 0.0005, AttackEnergyRecharge: 0.0005,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxEarthDamagePercent":      {976.2, 1171.5, 1464.3, 1757.1, 1952.4},
		"earthBreakTakenPercent":     {earthBreakTakenPercent},
		"durationMs":                 {durationMS},
		"kiboBreakEfficiencyPercent": {kiboBreakEfficiencyPercent},
		"traitDurationMs":            {traitDurationMS},
	},
}, newCard)
