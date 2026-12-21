package xiaomianfu

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/laladui"
	"maple/kibo/factor/initial/xietiao"
)

const (
	baseAttackPercent         = 0.9
	durationMS                = 16_000
	darkMarks                 = 1
	curseChancePercent        = 30
	curseDamagePerTickPercent = 4
	curseTickMS               = 2_000
	curseDurationMS           = 10_000
	curseFinalDamagePercent   = 12
	curseMaxStacks            = 1
)

var extraAttackCapPercent = []float64{4.5, 5.4, 6.8, 8.1, 9}

var extraAttackPer100AttackPercent = []float64{0.1385, 0.1731, 0.2269, 0.2769, 0.3115}

var initialCandidates = []string{
	laladui.ID, // 啦啦队
	xietiao.ID, // 协调
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

// 第 40 帧只有表现效果，第 45 帧才注入合击伤害。
var jointStrike = combat.NewKiboJointStrike("笑面蝠影", 56,
	combat.KiboHit{Frame: 45, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "xiaomianfu", Name: "笑面蝠", Rarity: "4星",
	ActiveSkill: "汹涌音波", CooldownMS: 18_000, JointStrike: jointStrike,
	// 控制器主轨 190 帧。两枚表现弹不另计，实际伤害来自 7 次交替音波和 4 次收尾。
	KiboElement: "dark", CastDurationMS: combat.FramesMS(190),
	Signature: []combat.KiboHit{
		{Count: 7, Percent: []float64{6.3, 7.6, 9.5, 11.4, 12.6}, ToughnessRatio: 0.052},
		{Name: "汹涌音波·收尾", Count: 4, Percent: []float64{25.8, 31, 38.7, 46.4, 51.6}, ToughnessRatio: 0.212},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"强酸体液"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.1394, Attack: 0.5735, Defense: 2.3974, BreakPower: 1, Overlimit: 0.5224, CritRate: 0.1325, CritDamage: 1.5,
		EnergyPerSecond: 0.1468, AutoEnergyRecharge: 0.0004, AttackEnergyRecharge: 0.0004,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxDarkDamagePercent":           {147.3, 177.2, 221.3, 265.4, 294.6},
		"baseAttackPercent":              {baseAttackPercent},
		"extraAttackPer100AttackPercent": extraAttackPer100AttackPercent,
		"extraAttackCapPercent":          extraAttackCapPercent,
		"durationMs":                     {durationMS},
		"darkMarks":                      {darkMarks},
		"curseChancePercent":             {curseChancePercent},
		"curseDamagePerTickPercent":      {curseDamagePerTickPercent},
		"curseTickMs":                    {curseTickMS},
		"curseDurationMs":                {curseDurationMS},
		"curseFinalDamagePercent":        {curseFinalDamagePercent},
		"curseMaxStacks":                 {curseMaxStacks},
	},
}, newCard)
