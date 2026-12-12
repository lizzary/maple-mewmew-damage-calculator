package kungfu

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10011, skill 1900530 (stars 1–5, in percent).
var teamAttackPercent = []float64{9, 11.25, 13.5, 15.75, 18}

var Definition = public.Starred(combat.Gear{
	ID: "kungfu", Name: "功夫是这样的！", Rarity: "紫色", Role: "增幅",
	Levels: map[int]combat.Stats{
		1:   {Attack: 59, Defense: 13, HP: 322, HPBonus: 0.0338},
		10:  {Attack: 98, Defense: 22, HP: 539, HPBonus: 0.0529},
		20:  {Attack: 142, Defense: 31, HP: 779, HPBonus: 0.072},
		30:  {Attack: 186, Defense: 41, HP: 1019, HPBonus: 0.0911},
		40:  {Attack: 229, Defense: 50, HP: 1259, HPBonus: 0.1103},
		50:  {Attack: 273, Defense: 60, HP: 1499, HPBonus: 0.1294},
		60:  {Attack: 317, Defense: 70, HP: 1739, HPBonus: 0.1485},
		70:  {Attack: 361, Defense: 79, HP: 1980, HPBonus: 0.1676},
		80:  {Attack: 404, Defense: 89, HP: 2220, HPBonus: 0.1868},
		90:  {Attack: 448, Defense: 98, HP: 2460, HPBonus: 0.2059},
		100: {Attack: 492, Defense: 108, HP: 2700, HPBonus: 0.225},
	},
	Skills: map[string][]float64{
		"teamAttackPercent": teamAttackPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
