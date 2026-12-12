package observation

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10132, skill 1900430 (stars 1–5, in percent).
var attackPercent = []float64{9, 11.25, 13.5, 15.75, 18}

var Definition = public.Starred(combat.Gear{
	ID: "observation", Name: "暗中观察", Rarity: "紫色", Role: "赋予",
	Levels: map[int]combat.Stats{
		1:   {Attack: 55, Defense: 14, HP: 335, HPBonus: 0.0338},
		10:  {Attack: 92, Defense: 24, HP: 560, HPBonus: 0.0529},
		20:  {Attack: 133, Defense: 35, HP: 810, HPBonus: 0.072},
		30:  {Attack: 174, Defense: 45, HP: 1060, HPBonus: 0.0911},
		40:  {Attack: 215, Defense: 56, HP: 1309, HPBonus: 0.1103},
		50:  {Attack: 257, Defense: 67, HP: 1559, HPBonus: 0.1294},
		60:  {Attack: 298, Defense: 77, HP: 1809, HPBonus: 0.1485},
		70:  {Attack: 339, Defense: 88, HP: 2059, HPBonus: 0.1676},
		80:  {Attack: 380, Defense: 99, HP: 2308, HPBonus: 0.1868},
		90:  {Attack: 421, Defense: 109, HP: 2558, HPBonus: 0.2059},
		100: {Attack: 462, Defense: 120, HP: 2808, HPBonus: 0.225},
	},
	Skills: map[string][]float64{
		"attackPercent": attackPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
