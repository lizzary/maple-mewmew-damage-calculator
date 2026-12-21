package yuguimian

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/yonggan"
)

const (
	skillHits                    = 10
	darkBreakTakenPercent        = 25
	durationMS                   = 16_000
	kiboAttackPerStackPercent    = 0.5
	vulnerabilityPerStackPercent = 0.4
	erosionMaxStacks             = 10
	erosionDurationMS            = 10_000
	kiboCritDamagePerMarkPercent = 2.2
	maxMarks                     = 10
)

var initialCandidates = []string{
	yonggan.ID, // 勇敢
	danshi.ID,  // 胆识
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("狱鬼爪", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "yuguimian", Name: "狱鬼面", Rarity: "5星",
	ActiveSkill: "狱火一闪", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "dark", KiboSecondary: "fire",
	CastDurationMS: combat.FramesMS(244),
	// 前五段斩击，后五段爆发。中间六段的倍率与削韧相同。
	Signature: []combat.KiboHit{
		{Count: 3, Percent: []float64{122, 146.4, 183, 219.6, 244}, ToughnessRatio: 0.108},
		{Count: 6, Percent: []float64{183, 219.6, 274.5, 329.5, 366.1}, ToughnessRatio: 0.162},
		{Percent: []float64{366.1, 439.3, 549.1, 658.9, 732.1}, ToughnessRatio: 0.323},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"暗焰侵蚀", "幽剑"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.6085, Attack: 1.4056, Defense: 0.5958, BreakPower: 1.5, Overlimit: 0.6198, CritRate: 0.4225, CritDamage: 1.5,
		EnergyPerSecond: 0.1546, AutoEnergyRecharge: 0.0006, AttackEnergyRecharge: 0.0006,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxSlashDarkDamagePercent":     {732, 878.4, 1098, 1317.8, 1464.2},
		"maxExplosionDarkDamagePercent": {1098.1, 1317.7, 1647.1, 1976.9, 2196.5},
		"darkBreakTakenPercent":         {darkBreakTakenPercent},
		"skillHits":                     {skillHits},
		"durationMs":                    {durationMS},
		"kiboAttackPerStackPercent":     {kiboAttackPerStackPercent},
		"vulnerabilityPerStackPercent":  {vulnerabilityPerStackPercent},
		"erosionMaxStacks":              {erosionMaxStacks},
		"erosionDurationMs":             {erosionDurationMS},
		"kiboCritDamagePerMarkPercent":  {kiboCritDamagePerMarkPercent},
		"maxMarks":                      {maxMarks},
	},
}, newCard)
