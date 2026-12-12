package painless

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10175, skill 1900140 (stars 1–5, in percent).
var attackPercent = []float64{10, 12.5, 15, 17.5, 20}

var Definition = public.Starred(combat.Gear{
	ID: "painless", Name: "一点都不痛", Rarity: "紫色", Role: "赋予",
	Levels: map[int]combat.Stats{
		1:   {Attack: 57, Defense: 14, HP: 322, HPBonus: 0.0338},
		10:  {Attack: 95, Defense: 24, HP: 539, HPBonus: 0.0529},
		20:  {Attack: 138, Defense: 35, HP: 779, HPBonus: 0.072},
		30:  {Attack: 180, Defense: 45, HP: 1019, HPBonus: 0.0911},
		40:  {Attack: 222, Defense: 56, HP: 1259, HPBonus: 0.1103},
		50:  {Attack: 265, Defense: 67, HP: 1499, HPBonus: 0.1294},
		60:  {Attack: 307, Defense: 77, HP: 1739, HPBonus: 0.1485},
		70:  {Attack: 350, Defense: 88, HP: 1980, HPBonus: 0.1676},
		80:  {Attack: 392, Defense: 99, HP: 2220, HPBonus: 0.1868},
		90:  {Attack: 435, Defense: 109, HP: 2460, HPBonus: 0.2059},
		100: {Attack: 477, Defense: 120, HP: 2700, HPBonus: 0.225},
	},
	Skills: map[string][]float64{
		"attackPercent": attackPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
