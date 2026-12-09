package xiaoyu

import "maple/combat"

// Percentages are the twelve displayed BWIKI skill tiers. Derived attacks
// use the level of the skill from which they originate.
var skills = map[string][]float64{
	"light":         {358, 394, 430, 465, 501, 537, 573, 609, 644, 680, 716, 752},
	"bondedLight":   {380, 418, 456, 494, 532, 570, 608, 646, 684, 722, 760, 798},
	"heavy":         {145, 160, 174, 189, 203, 218, 232, 247, 261, 276, 290, 305},
	"bondedHeavy":   {135, 149, 162, 176, 189, 203, 216, 230, 243, 257, 270, 284},
	"specialHeavy":  {160, 176, 192, 208, 224, 240, 256, 272, 288, 304, 320, 336},
	"bondedSpecial": {216, 238, 259, 281, 302, 324, 346, 367, 389, 410, 432, 454},
	"e":             {300, 330, 360, 390, 420, 450, 480, 510, 540, 570, 600, 630},
	"q":             {760, 836, 912, 988, 1064, 1140, 1216, 1292, 1368, 1444, 1520, 1596},
	"entry":         {200, 220, 240, 260, 280, 300, 320, 340, 360, 380, 400, 420},
}

func base(hp, attack, defense, overlimit float64) combat.Stats {
	return combat.Stats{HP: hp, Attack: attack, Defense: defense, CritRate: 0.05, CritDamage: 1.5, Overlimit: overlimit}
}

var Definition = combat.Character{
	ID: "xiaoyu", Name: "涂山小玉", Role: "猛攻", Element: "wind", Elements: []string{"wind", "light"},
	Levels: map[int]combat.Stats{
		1: base(254, 54, 3, 13.992), 10: base(436, 94, 12, 34.98), 20: base(643, 138, 22, 58.3), 30: base(902, 192, 33, 81.62),
		40: base(1163, 247, 43, 116.6), 50: base(1574, 335, 62, 163.24), 60: base(1986, 422, 82, 209.88),
		70: base(2401, 510, 103, 256.52), 80: base(2866, 609, 124, 326.48), 90: base(3335, 707, 144, 396.44), 100: base(3752, 795, 165, 466.4),
	},
	Skills:     skills,
	BreakPower: 375,
	Resources: map[string]combat.Resource{
		"light": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
		"heavy": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
		"entry": {EnergyGain: combat.Missing, ToughnessRatio: combat.Missing},
		"e":     {EnergyGain: 2.88, ToughnessRatio: 0.716},
		"q":     {EnergyGain: 0, ToughnessRatio: 2.2908},
	},
	New: func(b combat.Build) combat.Card { return &card{levels: b.Skills} },
}

const (
	bondKey          = "xiaoyu.bond"
	attackKey        = "xiaoyu.attack"
	bondDurationMS   = 10000
	attackDurationMS = 8000
	skillCooldownMS  = 16000
	entryCooldownMS  = 24000
	bondThreshold    = 100
	// One heavy input represents a complete attack. The project rotation
	// specifies the third input fills the gauge; model seven 5-point contacts.
	heavyGauge      = 35
	specialGauge    = 40
	bondMarks       = 2
	maxAttackStacks = 4
	attackPerStack  = 0.04
	bondedOverlimit = 0.25
)
