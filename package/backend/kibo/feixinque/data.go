package feixinque

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/buqubunao"
	"maple/kibo/factor/initial/jianren"
)

const (
	warmthPercent  = 14
	pickupWindowMS = 10_000
	ticks          = 5
	tickMS         = 1_000
)

var healPerTickMaxHPPercent = []float64{1.4, 1.7, 2.2, 2.6, 2.9}

var initialCandidates = []string{
	jianren.ID,   // 坚韧
	buqubunao.ID, // 不屈不挠
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

// 合击在第 39 帧发射，按发射即命中结算，早于角色一帧。
var jointStrike = combat.NewKiboJointStrike("飞信突袭", 40,
	combat.KiboHit{Frame: 39, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "feixinque", Name: "飞信雀", Rarity: "4星",
	ActiveSkill: "医疗快递", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wind", CastDurationMS: combat.FramesMS(195),
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 90, CooldownMS: 10_000, Priority: 3, GCDMS: 2_000, SelfGroup: 2, SelfMS: 10_000, PublicMS: 2_000}, // 504031
		{Frames: 94, CooldownMS: 4_000, Priority: 2, GCDMS: 2_000, SelfGroup: 1, SelfMS: 4_000, PublicMS: 2_000},   // 504081
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"暖绒绒"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.2485, Attack: 0.6386, Defense: 1.7433, BreakPower: 1, Overlimit: 0.5224, CritRate: 0.1325, CritDamage: 1.5,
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
		"healPerTickMaxHPPercent": healPerTickMaxHPPercent,
		"pickupWindowMs":          {pickupWindowMS},
		"ticks":                   {ticks},
		"tickMs":                  {tickMS},
		"healingReceivedPercent":  {warmthPercent},
	},
}, newCard)
