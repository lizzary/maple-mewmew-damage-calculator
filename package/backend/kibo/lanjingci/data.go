package lanjingci

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/kailang"
	"maple/kibo/factor/initial/kaixinguo"
	"maple/kibo/factor/initial/laladui"
)

const (
	spinHits                   = 4
	firstSpikeContact          = spinHits + 1 + 1 // 旋转、一次爆发后才结算冰刺
	spikes                     = 6 + 3
	baseAttackReductionPercent = 1.5
	spikeDurationMS            = 5_000
	durationMS                 = 16_000
	overlimitPerStackPercent   = 1.3
	crystalDurationMS          = 30_000
	maxStacks                  = 10
)

var extraAttackReductionCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var extraAttackReductionPer100AttackPercent = []float64{0.2308, 0.2885, 0.3769, 0.4615, 0.5192}

var initialCandidates = []string{
	kaixinguo.ID, // 开心果
	kailang.ID,   // 开朗
	laladui.ID,   // 啦啦队
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("蓝晶突击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var explosionIceDamagePercent = []float64{121.3, 145.6, 182, 218.4, 242.7}
var iceDamagePerSpikePercent = []float64{133.5, 160.2, 200.2, 240.2, 266.9}

var Definition = combat.NewKibo(combat.Gear{
	ID: "lanjingci", Name: "蓝晶刺", Rarity: "4星",
	ActiveSkill: "蓝晶旋转", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "ice", KiboSecondary: "earth", CastDurationMS: combat.FramesMS(313),
	// 两轮分别抛出六枚和三枚冰刺。每枚直击后即消失，不再计入落地碰撞。
	Signature: []combat.KiboHit{
		{Count: spinHits, Percent: []float64{106.2, 127.4, 159.3, 191.1, 212.3}, ToughnessRatio: 0.141},
		{Percent: explosionIceDamagePercent, ToughnessRatio: 0.162},
		{Count: spikes, Percent: iceDamagePerSpikePercent, ToughnessRatio: 0.178},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"蓄能结晶"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.0128, Attack: 0.8773, Defense: 1.7869, BreakPower: 1.5, Overlimit: 0.5224, CritRate: 0.1668, CritDamage: 1.5,
		EnergyPerSecond: 0.1869, AutoEnergyRecharge: 0.0008, AttackEnergyRecharge: 0.0008,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"maxIceDamagePercent":                     {424.8, 509.6, 637.2, 764.4, 849.2},
		"explosionIceDamagePercent":               explosionIceDamagePercent,
		"iceDamagePerSpikePercent":                iceDamagePerSpikePercent,
		"baseAttackReductionPercent":              {baseAttackReductionPercent},
		"extraAttackReductionPer100AttackPercent": extraAttackReductionPer100AttackPercent,
		"extraAttackReductionCapPercent":          extraAttackReductionCapPercent,
		"spikeDurationMs":                         {spikeDurationMS},
		"durationMs":                              {durationMS},
		"overlimitPerStackPercent":                {overlimitPerStackPercent},
		"crystalDurationMs":                       {crystalDurationMS},
		"maxStacks":                               {maxStacks},
	},
}, newCard)
