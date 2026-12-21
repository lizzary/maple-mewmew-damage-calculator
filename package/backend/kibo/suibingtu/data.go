package suibingtu

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/wujianbucui"
)

const (
	breakEfficiencyPercent = 25
	affinityPercent        = 7
	entryPercent           = 14
	durationMS             = 16000
	spearCount             = 7
)

var spearDamage = []float64{57.7, 69.3, 86.6, 103.9, 115.4}

var initialCandidates = []string{
	wujianbucui.ID, // 无坚不摧
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("碎冰刺击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "suibingtu", Name: "碎冰兔", Rarity: "6星",
	ActiveSkill: "雪律", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "ice", CastDurationMS: combat.FramesMS(215),
	Signature: []combat.KiboHit{
		{Count: spearCount, Percent: spearDamage, ToughnessRatio: 0.231},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"元素亲和", "机灵可爱"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.1267, Attack: 0.9366, Defense: 1.5266, BreakPower: 2, Overlimit: 0.5719, CritRate: 0.1781, CritDamage: 1.5,
		EnergyPerSecond: 0.2046, AutoEnergyRecharge: 0.0004, AttackEnergyRecharge: 0.0004,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"breakEfficiencyPercent":              {breakEfficiencyPercent},
		"iceSpearDamagePercent":               spearDamage,
		"spearCount":                          {spearCount},
		"iceMarks":                            {1},
		"kiboElementalDamagePercent":          {affinityPercent},
		"kiboElementalDamageReductionPercent": {affinityPercent},
		"kiboEntryAttackPercent":              {entryPercent},
		"kiboEntryBreakEfficiencyPercent":     {entryPercent},
	},
}, newCard)
