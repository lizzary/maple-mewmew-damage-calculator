package huntingstance

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10044, skill 1900550 (stars 1–5, in percent).
var fireDamagePercent = []float64{15, 18.75, 22.5, 26.25, 30}

var Definition = public.Starred(combat.Gear{
	ID: "huntingstance", Name: "狩猎姿态", Rarity: "紫色", Role: "猛攻",
	Levels: map[int]combat.Stats{
		1:   {Attack: 59, Defense: 13, HP: 322, Overlimit: 31},
		10:  {Attack: 98, Defense: 22, HP: 539, Overlimit: 48},
		20:  {Attack: 142, Defense: 31, HP: 779, Overlimit: 66},
		30:  {Attack: 186, Defense: 41, HP: 1019, Overlimit: 83},
		40:  {Attack: 229, Defense: 50, HP: 1259, Overlimit: 100},
		50:  {Attack: 273, Defense: 60, HP: 1499, Overlimit: 118},
		60:  {Attack: 317, Defense: 70, HP: 1739, Overlimit: 135},
		70:  {Attack: 361, Defense: 79, HP: 1980, Overlimit: 153},
		80:  {Attack: 404, Defense: 89, HP: 2220, Overlimit: 170},
		90:  {Attack: 448, Defense: 98, HP: 2460, Overlimit: 188},
		100: {Attack: 492, Defense: 108, HP: 2700, Overlimit: 205},
	},
	Skills: map[string][]float64{
		"fireDamagePercent": fireDamagePercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
