package huangyuaerbi

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/liluo"
	"maple/kibo/factor/initial/wusi"
)

const (
	lightDamagePercent       = 15
	critDamagePercent        = 15
	durationMS               = 16_000
	wisdomChancePercent      = 20
	wisdomSkillAttackPercent = 20
)

var initialCandidates = []string{
	liluo.ID, // 利落
	wusi.ID,  // 无私
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("沉思冲撞", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "huangyuaerbi", Name: "黄羽阿尔比", Rarity: "5星",
	ActiveSkill: "睿智勾拳", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "light", CastDurationMS: combat.FramesMS(439),
	Signature: []combat.KiboHit{
		{Count: 5, Percent: []float64{183.2, 219.9, 274.9, 329.8, 366.5}, ToughnessRatio: 0.145},
		{Name: "光标记爆炸", Count: 4, Percent: []float64{152.7, 183.2, 229.1, 274.9, 305.4}, ToughnessRatio: 0.121},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"聪慧眼神"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.7661, Attack: 0.9553, Defense: 0.963, BreakPower: 2, Overlimit: 0.6198, CritRate: 0.2443, CritDamage: 1.5,
		EnergyPerSecond: 0.1124, AutoEnergyRecharge: 0.0002, AttackEnergyRecharge: 0.0002,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxLightDamagePercent":       {916, 1099.5, 1374.5, 1649, 1832.5},
		"explosionLightDamagePercent": {610.8, 732.8, 916.4, 1099.6, 1221.6},
		"lightDamagePercent":          {lightDamagePercent},
		"critDamagePercent":           {critDamagePercent},
		"durationMs":                  {durationMS},
		"wisdomChancePercent":         {wisdomChancePercent},
		"wisdomSkillAttackPercent":    {wisdomSkillAttackPercent},
	},
}, newCard)
