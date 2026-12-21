package xingyunyio

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/xingguangyinli"
)

const (
	vortexName               = "星云连射·漩涡"
	maxNebulaStacks          = 10
	nebulaDurationMS         = 12_000
	chaosChancePercent       = 20
	baseAttackPercent        = 1.5
	partnerDarkDamagePercent = 14
)

var extraAttackCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}
var vulnerabilityPercent = []float64{0.8, 1, 1.2, 1.4, 1.6}

var perUnit = []float64{0.2308, 0.2885, 0.3769, 0.4615, 0.5192}

const auraDurationMS = 15000
const buffDurationMS = 16000

var conditions = [...]struct {
	key, name string
	status    combat.TargetCondition
	duration  int
}{
	{"xingyunyio.poison", "中毒", combat.DOTTarget, 30_000},
	{"xingyunyio.wound", "裂伤", combat.WoundTarget, 30_000},
	{"xingyunyio.freeze", "冰冻", combat.FrozenTarget, 2_000}, // 14005
	{"kibo.paralysis", "麻痹", combat.ParalyzedTarget, 9_500},
}

var initialCandidates = []string{
	xingguangyinli.ID, // 星光引力
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var missileDamagePercent = []float64{77.3, 92.7, 115.9, 139.1, 154.6}
var explosionDamagePercent = []float64{386.4, 463.7, 579.6, 695.6, 772.9}

var jointStrike = combat.NewKiboJointStrike("星云碎爪", 56,
	combat.KiboHit{Frame: 40, Percent: []float64{251.1, 351.6, 452, 552.5, 652.9}},
)

var Definition = combat.NewKibo(combat.Gear{
	ID: "xingyunyio", Name: "星云伊欧", Rarity: "9星",
	ActiveSkill: "星云连射", CooldownMS: 18_000, JointStrike: jointStrike,
	KiboElement: "dark", KiboSecondary: "thunder", CastDurationMS: combat.FramesMS(227),
	Signature: []combat.KiboHit{
		{Name: "星云连射·飞弹", Count: 10, Percent: missileDamagePercent, ToughnessRatio: 0.048},
		{Name: vortexName, Count: 9, Percent: []float64{85.9, 103, 128.8, 154.6, 171.7}, ToughnessRatio: 0.054},
		{Name: "星云连射·爆炸", Percent: explosionDamagePercent, ToughnessRatio: 0.242},
	},
	InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
	Traits: []string{"幽暗氛围", "混沌星云"},
	Levels: combat.KiboLevels(combat.Stats{
		HP: 0.803, Attack: 1.2889, Defense: 1.2632, BreakPower: 1, Overlimit: 0.5609, CritRate: 0.3201, CritDamage: 1.5,
		EnergyPerSecond: 0.2007, AutoEnergyRecharge: 0.0005, AttackEnergyRecharge: 0.0005,
	}),
	SourceBonuses: []combat.Stats{
		2: {HPFlat: 1600, AttackFlat: 50, DefenseFlat: 42},
		3: {HPFlat: 3200, AttackFlat: 100, DefenseFlat: 84, BreakPower: 3, Overlimit: 48, OverlimitCritRate: 0.05},
		4: {HPFlat: 6400, AttackFlat: 200, DefenseFlat: 168, BreakPower: 6, Overlimit: 96, OverlimitCritRate: 0.1},
		5: {HPFlat: 11200, AttackFlat: 350, DefenseFlat: 294, BreakPower: 9, Overlimit: 144, OverlimitCritRate: 0.152},
		6: {HPFlat: 13500, AttackFlat: 450, DefenseFlat: 338, BreakPower: 25, Overlimit: 336, OverlimitCritRate: 0.36},
	},
	Skills: map[string][]float64{
		"missileDamagePercent":     missileDamagePercent,
		"vortexDamagePercent":      {773.1, 927, 1159.2, 1391.4, 1545.3},
		"explosionDamagePercent":   explosionDamagePercent,
		"baseAttackPercent":        {baseAttackPercent},
		"extraAttackPer100Percent": perUnit,
		"extraAttackCapPercent":    extraAttackCapPercent,
		"vulnerabilityPercent":     vulnerabilityPercent,
		"maxNebulaStacks":          {maxNebulaStacks},
		"partnerDarkDamagePercent": {partnerDarkDamagePercent},
		"chaosChancePercent":       {chaosChancePercent},
	},
}, newCard)
