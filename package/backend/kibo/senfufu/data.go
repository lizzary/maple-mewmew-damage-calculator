package senfufu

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
	entryPercent      = 14
	critDamagePercent = 9
	durationMS        = 16_000
	woodMarksConsumed = 1
	seedCount         = 15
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

var (
	seedDamagePercent  = []float64{21.9, 26.3, 32.9, 39.4, 43.8}
	thornDamagePercent = []float64{49.3, 59.1, 73.9, 88.7, 98.6}
)

var jointStrike = combat.NewKiboJointStrike("浮浮重击", 40,
	combat.KiboHit{Frame: 37, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "senfufu", Name: "森浮浮", Rarity: "5星",
	ActiveSkill: "荆棘领域", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wood", CastDurationMS: combat.FramesMS(370),
	// 每颗种子穿透一次，落地后再命中一次荆棘。
	Signature: []combat.KiboHit{
		{Count: seedCount, Percent: seedDamagePercent, ToughnessRatio: 0.043},
		{Count: seedCount, Percent: thornDamagePercent, ToughnessRatio: 0.097},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"机灵可爱"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.7481, Attack: 1.0453, Defense: 1.1466, BreakPower: 1, Overlimit: 1.3185, CritRate: 0.1909, CritDamage: 1.5,
		EnergyPerSecond: 0.1124, AutoEnergyRecharge: 0, AttackEnergyRecharge: 0,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"seedDamagePercent":          seedDamagePercent,
		"thornDamagePercent":         thornDamagePercent,
		"seedCount":                  {seedCount},
		"woodMarksConsumed":          {woodMarksConsumed},
		"durationMs":                 {durationMS},
		"selfCritDamagePercent":      {critDamagePercent},
		"entryAttackAndBreakPercent": {entryPercent},
	},
}, newCard)
