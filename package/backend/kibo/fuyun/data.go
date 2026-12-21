package fuyun

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/lixing"
	"maple/kibo/factor/initial/naixin"
)

const (
	warmthPercent = 14
	waterMarks    = 1
	ticks         = 5
	tickMS        = 2_000
)

var healPerTickMaxHPPercent = []float64{0.4, 0.5, 0.6, 0.8, 0.9}

var initialCandidates = []string{
	lixing.ID, // 理性
	naixin.ID, // 耐心
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

var jointStrike = combat.NewKiboJointStrike("浮云撞击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "fuyun", Name: "浮云", Rarity: "5星",
	ActiveSkill: "绽源之云", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "water", CastDurationMS: combat.FramesMS(721),
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"暖绒绒"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.3786, Attack: 0.6625, Defense: 1.8351, BreakPower: 1, Overlimit: 0.5499, CritRate: 0.1374, CritDamage: 1.5,
		EnergyPerSecond: 0.1124, AutoEnergyRecharge: 0.0008, AttackEnergyRecharge: 0.0008,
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
		"waterMarks":              {waterMarks},
		"healingReceivedPercent":  {warmthPercent},
		"ticks":                   {ticks},
		"tickMs":                  {tickMS},
	},
}, newCard)
