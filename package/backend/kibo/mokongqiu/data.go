package mokongqiu

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/lixing"
	"maple/kibo/factor/initial/naixin"
)

const (
	baseOverlimitPercent = 1.5
	overlimitDurationMS  = 16_000
	windDamagePercent    = 9
	windDurationMS       = 8_000
)

var extraOverlimitCap = []float64{7.5, 9, 11.3, 13.5, 15}

var overlimitPer100OverlimitPercent = []float64{0.4, 0.5, 0.6533, 0.8, 0.9}

var healKiboMaxHPPercent = []float64{4.2, 5, 6.3, 7.5, 8.4}

var initialCandidates = []string{
	lixing.ID, // 理性
	naixin.ID, // 耐心
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var jointStrike = combat.NewKiboJointStrike("摩空一击", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "mokongqiu", Name: "摩空球", Rarity: "3星",
	ActiveSkill: "摩空速运", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "wind", CastDurationMS: combat.FramesMS(184),
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"风压"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.2718, Attack: 0.552, Defense: 1.9097, BreakPower: 1, Overlimit: 0.4949, CritRate: 0.1275, CritDamage: 1.5,
		EnergyPerSecond: 0.329, AutoEnergyRecharge: 0.0008, AttackEnergyRecharge: 0.0008,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, CritRate: 0.0455},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, CritRate: 0.091},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, CritRate: 0.1375},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, CritRate: 0.3375},
	},
	Skills: map[string][]float64{
		"healKiboMaxHPPercent":            healKiboMaxHPPercent,
		"baseOverlimitPercent":            {baseOverlimitPercent},
		"overlimitPer100OverlimitPercent": overlimitPer100OverlimitPercent,
		"extraOverlimitCapPercent":        extraOverlimitCap,
		"overlimitDurationMs":             {overlimitDurationMS},
		"windDamagePercent":               {windDamagePercent},
		"windDurationMs":                  {windDurationMS},
	},
}, newCard)
