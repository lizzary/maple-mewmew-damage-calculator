package wuqiuwa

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
	baseDarkVulnerabilityPercent = 1.5
	durationMS                   = 16_000
	curseChancePercent           = 30
	curseDamagePerTickPercent    = 4
	curseTickMS                  = 2_000
	curseDurationMS              = 10_000
	curseFinalDamagePercent      = 12
	curseMaxStacks               = 1
)

var extraDarkVulnerabilityCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var extraDarkVulnerabilityPer100AttackPercent = []float64{0.2308, 0.2885, 0.3769, 0.4615, 0.5192}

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

var jointStrike = combat.NewKiboJointStrike("雾球猛砸", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "wuqiuwa", Name: "雾球蛙", Rarity: "3星",
	ActiveSkill: "雾球毒舌", CooldownMS: 18_000, JointStrike: jointStrike,
	// 10–60 帧的局部缓速轨已禁用。持续接触次数按五档总倍率与单段倍率核对。
	KiboElement: "dark", CastDurationMS: combat.FramesMS(282),
	Signature: []combat.KiboHit{
		{Count: 10, Percent: []float64{98.7, 118.4, 148, 177.6, 197.3}, ToughnessRatio: 0.121},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"强酸体液"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.0817, Attack: 0.552, Defense: 2.3538, BreakPower: 1, Overlimit: 0.4949, CritRate: 0.1275, CritDamage: 1.5,
		EnergyPerSecond: 0.1771, AutoEnergyRecharge: 0.0003, AttackEnergyRecharge: 0.0003,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"maxDarkDamagePercent":                      {987, 1184, 1480, 1776, 1973},
		"baseDarkVulnerabilityPercent":              {baseDarkVulnerabilityPercent},
		"extraDarkVulnerabilityPer100AttackPercent": extraDarkVulnerabilityPer100AttackPercent,
		"extraDarkVulnerabilityCapPercent":          extraDarkVulnerabilityCapPercent,
		"durationMs":                                {durationMS},
		"curseChancePercent":                        {curseChancePercent},
		"curseDamagePerTickPercent":                 {curseDamagePerTickPercent},
		"curseTickMs":                               {curseTickMS},
		"curseDurationMs":                           {curseDurationMS},
		"curseFinalDamagePercent":                   {curseFinalDamagePercent},
		"curseMaxStacks":                            {curseMaxStacks},
	},
}, newCard)
