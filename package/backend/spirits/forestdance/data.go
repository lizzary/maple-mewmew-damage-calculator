package forestdance

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10240, skill 1901080 (stars 1–5, in percent).
var (
	damagePercent    = []float64{10, 12.5, 15, 17.5, 20}
	reductionPercent = []float64{10, 12.5, 15, 17.5, 20}
)

var Definition = public.Starred(combat.Gear{
	ID: "forestdance", Name: "林间舞会", Rarity: "金色", Role: "赋予",
	Levels: map[int]combat.Stats{
		1:   {Attack: 72, Defense: 18, HP: 408, HPBonus: 0.0428},
		10:  {Attack: 120, Defense: 30, HP: 682, HPBonus: 0.067},
		20:  {Attack: 174, Defense: 44, HP: 986, HPBonus: 0.0912},
		30:  {Attack: 228, Defense: 57, HP: 1291, HPBonus: 0.1154},
		40:  {Attack: 282, Defense: 71, HP: 1595, HPBonus: 0.1397},
		50:  {Attack: 335, Defense: 84, HP: 1899, HPBonus: 0.1639},
		60:  {Attack: 389, Defense: 98, HP: 2203, HPBonus: 0.1881},
		70:  {Attack: 443, Defense: 111, HP: 2507, HPBonus: 0.2123},
		80:  {Attack: 497, Defense: 125, HP: 2812, HPBonus: 0.2366},
		90:  {Attack: 550, Defense: 138, HP: 3116, HPBonus: 0.2608},
		100: {Attack: 604, Defense: 152, HP: 3420, HPBonus: 0.285},
	},
	Skills: map[string][]float64{
		"damagePercent":    damagePercent,
		"reductionPercent": reductionPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
