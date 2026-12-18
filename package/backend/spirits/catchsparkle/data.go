package catchsparkle

import (
	"maple/combat"
	"maple/spirits/public"
)

const (
	hitIntervalMS = 10   // 19011203.triggerInv
	recoveryMS    = 2000 // 19011204.functionParams[0]
)

// Soul essence 10220, skill 1901120 (stars 1–5, in percent).
var attackPercent = []float64{16, 20, 24, 28, 32}

var Definition = public.Starred(combat.Gear{
	ID: "catchsparkle", Name: "捕捉「闪亮」", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 66, Defense: 16, HP: 352, AttackBonus: 0.0308},
		10:  {Attack: 111, Defense: 27, HP: 589, AttackBonus: 0.0482},
		20:  {Attack: 160, Defense: 39, HP: 851, AttackBonus: 0.0656},
		30:  {Attack: 209, Defense: 51, HP: 1114, AttackBonus: 0.083},
		40:  {Attack: 259, Defense: 63, HP: 1377, AttackBonus: 0.1005},
		50:  {Attack: 308, Defense: 76, HP: 1639, AttackBonus: 0.1179},
		60:  {Attack: 358, Defense: 88, HP: 1902, AttackBonus: 0.1353},
		70:  {Attack: 407, Defense: 100, HP: 2164, AttackBonus: 0.1527},
		80:  {Attack: 456, Defense: 112, HP: 2427, AttackBonus: 0.1702},
		90:  {Attack: 506, Defense: 124, HP: 2689, AttackBonus: 0.1876},
		100: {Attack: 555, Defense: 136, HP: 2952, AttackBonus: 0.205},
	},
	Skills: map[string][]float64{
		"attackPercent": attackPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
