package tuotuolong

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/boai"
	"maple/kibo/factor/initial/wenrou"
)

const (
	baseAttackPercent     = 0.9
	lightOverlimitPercent = 22
	durationMS            = 8000
)

var extraAttackCap = []float64{4.5, 5.4, 6.8, 8.1, 9}

var perUnit = []float64{0.103, 0.129, 0.169, 0.206, 0.231}

var initialCandidates = []string{
	wenrou.ID, // 温柔
	boai.ID,   // 博爱
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("驮驮重压", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "tuotuolong", Name: "驮驮龙", Rarity: "3星",
	ActiveSkill: "震地回响", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "light", CastDurationMS: combat.FramesMS(80),
	Signature: []combat.KiboHit{
		{Count: 3, Percent: []float64{52.4, 62.9, 78.6, 94.3, 104.8}, ToughnessRatio: 0.539},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"折光表皮"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.0226, Attack: 0.8444, Defense: 1.6103, BreakPower: 1, Overlimit: 0.4949, CritRate: 0.1606, CritDamage: 1.5,
		EnergyPerSecond: 0.1391, AutoEnergyRecharge: 0.0003, AttackEnergyRecharge: 0.0003,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxLightDamagePercent":       {157.2, 188.7, 235.8, 282.9, 314.4},
		"baseAttackPercent":           {baseAttackPercent},
		"attackPer1000HPPercent":      perUnit,
		"extraAttackCapPercent":       extraAttackCap,
		"lightOverlimitDamagePercent": {lightOverlimitPercent}, // 保留旧目录键，修正属性 229。
	},
}, newCard)
