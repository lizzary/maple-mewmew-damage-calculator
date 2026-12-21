package luoguanlinghu

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/kailang"
	"maple/kibo/factor/initial/kaixinguo"
)

const (
	// 第 45、75、105 帧各生成三束独立光束，按所有弹道全中计。
	beamCount                = 3 * 3
	woodMarks                = 1
	baseCritRatePercent      = 0.9
	durationMS               = 16_000
	critDamagePercent        = 6.5
	overlimitCritRatePercent = 6.5
	furDurationMS            = 15_000
)

var extraCritRateCapPercent = []float64{4.5, 5.4, 6.8, 8.1, 9}

var extraCritRatePer10CritRatePercent = []float64{0.514, 0.643, 0.843, 1.029, 1.157}

var initialCandidates = []string{
	kaixinguo.ID, // 开心果
	kailang.ID,   // 开朗
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("萝冠扫尾", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var woodBeamDamagePercent = []float64{24.3, 29.1, 36.4, 43.7, 48.6}

var Definition = combat.NewKibo(combat.Gear{
	ID: "luoguanlinghu", Name: "萝冠灵狐", Rarity: "5星",
	ActiveSkill: "萝冠之息", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wood", CastDurationMS: combat.FramesMS(170),
	Signature: []combat.KiboHit{
		{Count: beamCount, Percent: woodBeamDamagePercent, ToughnessRatio: 1.616},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"华贵皮毛"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.8382, Attack: 1.2705, Defense: 1.0548, BreakPower: 1, Overlimit: 0.5499, CritRate: 0.3156, CritDamage: 1.5,
		EnergyPerSecond: 0.1124, AutoEnergyRecharge: 0.0005, AttackEnergyRecharge: 0.0005,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"woodBeamDamagePercent":             woodBeamDamagePercent,
		"baseCritRatePercent":               {baseCritRatePercent},
		"extraCritRatePer10CritRatePercent": extraCritRatePer10CritRatePercent,
		"extraCritRateCapPercent":           extraCritRateCapPercent,
		"beamCount":                         {beamCount},
		"woodMarks":                         {woodMarks},
		"durationMs":                        {durationMS},
		"critDamagePercent":                 {critDamagePercent},
		"overlimitCritRatePercent":          {overlimitCritRatePercent},
		"furDurationMs":                     {furDurationMS},
		"kiboControlImmunity":               {1},
	},
}, newCard)
