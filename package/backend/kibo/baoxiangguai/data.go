package baoxiangguai

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/congrong"
	"maple/kibo/factor/initial/jiejian"
)

const (
	vulnerabilityDurationMS = 10_000

	baseDarkVulnerabilityPercent    = 1.5
	poisonDamagePerTickPercent      = 0.4
	mistDurationMS                  = 5_000
	mistTickMS                      = 500
	extraHitAfterMS                 = 3_000
	mistHits                        = 1 + mistDurationMS/mistTickMS
	hitsBeforeBurst                 = 1 + extraHitAfterMS/mistTickMS
	poisonDefensePenetrationPercent = 100
	poisonToughnessRatio            = 0.2
	poisonTickMS                    = 1_000
	poisonDurationMS                = 30_000
	poisonMaxStacks                 = 9
	kiboAttackPercent               = 10
	traitDurationMS                 = 15_000
)

var extraDarkVulnerabilityCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var extraDarkVulnerabilityPer100AttackPercent = []float64{0.2308, 0.2885, 0.3769, 0.4615, 0.5192}

var initialCandidates = []string{
	jiejian.ID,  // 节俭
	congrong.ID, // 从容
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("宝箱突袭", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var darkDamagePerTickPercent = []float64{76.2, 91.5, 114.3, 137.2, 152.5}
var extraDarkDamagePercent = []float64{148, 177.6, 222, 266.4, 296}

var Definition = combat.NewKibo(combat.Gear{
	ID: "baoxiangguai", Name: "宝箱怪", Rarity: "3星",
	ActiveSkill: "幽幽雾气", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "dark", CastDurationMS: combat.FramesMS(281),
	// 雾气出场即判定，5.1 秒销毁，含首尾共 11 次接触。连续接触满 3 秒另爆发一次。
	Signature: []combat.KiboHit{
		{Count: hitsBeforeBurst, Percent: darkDamagePerTickPercent, ToughnessRatio: .125},
		{Name: "幽幽雾气·爆发", Percent: extraDarkDamagePercent, ToughnessRatio: .242},
		{Count: mistHits - hitsBeforeBurst, Percent: darkDamagePerTickPercent, ToughnessRatio: .125},
	},
	OrdinarySkills: []combat.KiboSkillTiming{
		{Frames: 115, CooldownMS: 5_000, Priority: 2, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000}, // 509006
		{Frames: 119, CooldownMS: 3_000, Priority: 2, GCDMS: 2_000, SelfGroup: 50_000, SelfMS: 2_000}, // 509001
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"逆向转化"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.765, Attack: 1.1786, Defense: 1.1352, BreakPower: 1, Overlimit: 0.4949, CritRate: 0.2928, CritDamage: 1.5,
		EnergyPerSecond: 0.1391, AutoEnergyRecharge: 0, AttackEnergyRecharge: 0,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"darkDamagePerTickPercent":                  darkDamagePerTickPercent,
		"baseDarkVulnerabilityPercent":              {baseDarkVulnerabilityPercent},
		"extraDarkVulnerabilityPer100AttackPercent": extraDarkVulnerabilityPer100AttackPercent,
		"extraDarkVulnerabilityCapPercent":          extraDarkVulnerabilityCapPercent,
		"extraDarkDamagePercent":                    extraDarkDamagePercent,
		"poisonDamagePerTickPercent":                {poisonDamagePerTickPercent},
		"vulnerabilityDurationMs":                   {vulnerabilityDurationMS},
		"mistDurationMs":                            {mistDurationMS},
		"mistTickMs":                                {mistTickMS},
		"extraHitAfterMs":                           {extraHitAfterMS},
		"poisonDefensePenetrationPercent":           {poisonDefensePenetrationPercent},
		"poisonTickMs":                              {poisonTickMS},
		"poisonDurationMs":                          {poisonDurationMS},
		"poisonMaxStacks":                           {poisonMaxStacks},
		"kiboAttackPercent":                         {kiboAttackPercent},
		"traitDurationMs":                           {traitDurationMS},
	},
}, newCard)
