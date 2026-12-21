package sirong

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/mengmengtianxin"
)

const (
	markEnergy            = 1
	furSkillDamagePercent = 80
	attackPerHitPercent   = 1.8
	maxAttackStacks       = 20
)

var initialCandidates = []string{
	mengmengtianxin.ID, // 萌萌甜心
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var jointStrike = combat.NewKiboJointStrike("丝绒砰砰", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "sirong", Name: "丝绒", Rarity: "9星",
	ActiveSkill: "绒心光线", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "light", KiboSecondary: "fire", CastDurationMS: combat.FramesMS(108),
	Signature: []combat.KiboHit{
		{Count: 4, Percent: []float64{439.8, 527.7, 659.7, 791.6, 879.5}, ToughnessRatio: 0.404},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"温暖绒毛", "聚能花纹"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.0492, Attack: 0.7406, Defense: 1.4504, BreakPower: 1, Overlimit: 1.3449, CritRate: 0.1575, CritDamage: 1.5,
		EnergyPerSecond: 0.1146, AutoEnergyRecharge: 0.0006, AttackEnergyRecharge: 0.0006,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"maxLightDamagePercent":   {1759.2, 2110.8, 2638.8, 3166.4, 3518},
		"kiboAttackPerHitPercent": {attackPerHitPercent},
		"maxAttackStacks":         {maxAttackStacks},
		"kiboSkillDamagePercent":  {furSkillDamagePercent},
		"teamEnergyPerMark":       {markEnergy},
		"kiboEnergyPerMarkGain":   {0},
	},
}, newCard)
