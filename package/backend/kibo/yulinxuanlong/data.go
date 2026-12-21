package yulinxuanlong

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/chaodaoti"
)

const (
	dragonBloodPercent                          = 4.7
	crystals                                    = 10
	maxBeams                                    = 13
	iceMarks                                    = 1
	baseIceVulnerabilityPercent                 = 0.5
	extraIceVulnerabilityPer100OverlimitPercent = 0.1467
	extraIceVulnerabilityCapPercent             = 2.7
	maxStacks                                   = 5
	durationMS                                  = 16_000
	freezeDurationMS                            = 2_000
	freezeCooldownMS                            = 30_000
)

var initialCandidates = []string{
	chaodaoti.ID, // 超导体
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var (
	icicleDamage    = []float64{285, 342, 427.6, 513.1, 570.1}
	beamDamage      = []float64{131.6, 157.9, 197.3, 236.8, 263.1}
	explosionDamage = []float64{855.1, 1026.1, 1282.7, 1539.2, 1710.2}
)

var jointStrike = combat.NewKiboJointStrike("极地吐息", 40,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "yulinxuanlong", Name: "玉鳞玄龙", Rarity: "8星",
	ActiveSkill: "冰华乱舞", CooldownMS: 24_000, JointStrike: jointStrike,
	KiboElement: "ice", CastDurationMS: combat.FramesMS(260),
	Signature: []combat.KiboHit{
		{Name: "冰华乱舞·冰锥", Percent: icicleDamage, ToughnessRatio: 0.162},
		{Name: "冰华乱舞·冰束", Count: maxBeams, Percent: beamDamage, ToughnessRatio: 0.075},
		{Name: "冰华乱舞·引爆", Percent: explosionDamage, ToughnessRatio: 0.485},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"极寒王威", "龙族血脉"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 1.3526, Attack: 0.6294, Defense: 2.1306, BreakPower: 1, Overlimit: 0.594, CritRate: 0.1454, CritDamage: 1.5,
		EnergyPerSecond: 0.1214, AutoEnergyRecharge: 0.0003, AttackEnergyRecharge: 0.0003,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"iceDamagePercent":            icicleDamage,
		"iceDamagePerBeamPercent":     beamDamage,
		"explosionIceDamagePercent":   explosionDamage,
		"crystals":                    {crystals},
		"maxBeams":                    {maxBeams},
		"iceMarks":                    {iceMarks},
		"baseIceVulnerabilityPercent": {baseIceVulnerabilityPercent},
		"extraIceVulnerabilityPer100OverlimitPercent": {extraIceVulnerabilityPer100OverlimitPercent},
		"extraIceVulnerabilityCapPercent":             {extraIceVulnerabilityCapPercent},
		"maxStacks":                                   {maxStacks},
		"durationMs":                                  {durationMS},
		"freezeDurationMs":                            {freezeDurationMS},
		"freezeCooldownMs":                            {freezeCooldownMS},
		"dragonBloodPercent":                          {dragonBloodPercent},
	},
}, newCard)
