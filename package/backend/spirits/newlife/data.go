package newlife

import (
	"maple/combat"
	"maple/spirits/public"
)

const (
	markWindowMS = 6000
	durationMS   = 20000
)

// Soul essence 10146, skill 1900420 (stars 1–5, in percent).
var attackPercent = []float64{18, 22.5, 27, 31.5, 36}

var Definition = public.Starred(combat.Gear{
	ID: "newlife", Name: "新生", Role: "赋予", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 74, Defense: 19, HP: 443, HPBonus: 0.045},
		10:  {Attack: 124, Defense: 32, HP: 740, HPBonus: 0.0705},
		20:  {Attack: 179, Defense: 46, HP: 1069, HPBonus: 0.096},
		30:  {Attack: 234, Defense: 60, HP: 1399, HPBonus: 0.1215},
		40:  {Attack: 289, Defense: 75, HP: 1729, HPBonus: 0.147},
		50:  {Attack: 344, Defense: 89, HP: 2059, HPBonus: 0.1725},
		60:  {Attack: 399, Defense: 103, HP: 2389, HPBonus: 0.198},
		70:  {Attack: 455, Defense: 117, HP: 2719, HPBonus: 0.2235},
		80:  {Attack: 510, Defense: 132, HP: 3048, HPBonus: 0.249},
		90:  {Attack: 565, Defense: 146, HP: 3378, HPBonus: 0.2745},
		100: {Attack: 620, Defense: 160, HP: 3708, HPBonus: 0.3},
	},
	Skills: map[string][]float64{
		"attackPercent": attackPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
