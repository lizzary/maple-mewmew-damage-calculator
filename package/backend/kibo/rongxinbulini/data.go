package rongxinbulini

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/xianglezhuyi"
)

const (
	attackPerHitPercent   = 0.8
	maxAttackStacks       = 20
	attackDurationSeconds = 16
	lightMarks            = 2
)

var initialCandidates = []string{
	xianglezhuyi.ID, // 享乐主义
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var bombLightDamagePercent = []float64{33.3, 40, 50, 60, 66.7}

var jointStrike = combat.NewKiboJointStrike("绒绒锤", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "rongxinbulini", Name: "绒心布里尼", Rarity: "9星",
	ActiveSkill: "绒心炸弹", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "light", KiboSecondary: "fire", CastDurationMS: combat.FramesMS(241),
	// 十批小炸弹共 25 枚，巨大炸弹本体和后续爆炸共四段。
	Signature: []combat.KiboHit{
		{Name: "绒心炸弹·小炸弹", Count: 25, Percent: bombLightDamagePercent, ToughnessRatio: 0.054},
		{Name: "绒心炸弹·巨大炸弹", Count: 4, Percent: []float64{50, 60, 75, 90, 100}, ToughnessRatio: 0.081},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"辉瞳", "弹跳甜心"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.2316, Attack: 0.7406, Defense: 1.4504, BreakPower: 1, Overlimit: 0.6322, CritRate: 0.2479, CritDamage: 1.5,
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
		"bombLightDamagePercent":       bombLightDamagePercent,
		"largeBombLightDamagePercent":  {200, 240, 300, 360, 400},
		"lightMarks":                   {lightMarks},
		"kiboDamageAgainstDarkPercent": {14},
		"kiboAttackPerHitPercent":      {attackPerHitPercent},
		"maxAttackStacks":              {maxAttackStacks},
		"attackDurationSeconds":        {attackDurationSeconds},
	},
}, newCard)
