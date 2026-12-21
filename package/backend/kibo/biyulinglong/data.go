package biyulinglong

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/chengcherushui"
)

const (
	dragonBloodPercent = 4.7
	breakPercent       = 25
	hpThresholdPercent = 80
	critDamagePercent  = 22
)

const buffDurationMS = 16000

var initialCandidates = []string{
	chengcherushui.ID, // 澄澈如水
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var torrentPercent = []float64{125.5, 150.6, 188.3, 225.9, 251}

var jointStrike = combat.NewKiboJointStrike("灵龙扫尾", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "biyulinglong", Name: "碧羽灵龙", Rarity: "6星",
	ActiveSkill: "碧灵激流", CooldownMS: 24_000, JointStrike: jointStrike,
	SignatureGroup: 50_000, // 50002616，与两招普通技能共用
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 105, CooldownMS: 26_000, Priority: 4, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000}, // 502074
		{Frames: 165, CooldownMS: 10_000, Priority: 4, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000}, // 502032
	},
	KiboElement: "water", KiboSecondary: "wood", CastDurationMS: combat.FramesMS(234),
	Signature: []combat.KiboHit{
		{Name: "碧灵激流·激流", Percent: torrentPercent, ToughnessRatio: 0.115},
		{Name: "碧灵激流·激流", Count: 5, Percent: []float64{175.7, 210.9, 263.6, 316.3, 351.4}, ToughnessRatio: 0.162},
		{Name: "碧灵激流·激流", Count: 6, Percent: torrentPercent, ToughnessRatio: 0.115},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"心眼", "龙族血脉"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.6467, Attack: 1.4463, Defense: 0.7151, BreakPower: 1, Overlimit: 0.7194, CritRate: 0.4347, CritDamage: 1.5,
		EnergyPerSecond: 0.2046, AutoEnergyRecharge: 0.0005, AttackEnergyRecharge: 0.0005,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"waterDamagePercent":     {1757, 2108.7, 2636.1, 3162.8, 3514},
		"breakEfficiencyPercent": {breakPercent},
		"hpThresholdPercent":     {hpThresholdPercent},
		"kiboCritDamagePercent":  {critDamagePercent},
		"kiboPanelPercent":       {dragonBloodPercent},
	},
}, newCard)
