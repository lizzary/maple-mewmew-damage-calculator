package mealsoon

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10225, skill 1901160 (stars 1–5, in percent).
var attackPercent = []float64{4.5, 5.63, 6.75, 7.88, 9}

var Definition = public.Starred(combat.Gear{
	ID: "mealsoon", Name: "美味稍等片刻", Rarity: "紫色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 53, Defense: 13, HP: 301, Overlimit: 29},
		10:  {Attack: 89, Defense: 22, HP: 503, Overlimit: 45},
		20:  {Attack: 128, Defense: 32, HP: 727, Overlimit: 61},
		30:  {Attack: 168, Defense: 42, HP: 951, Overlimit: 77},
		40:  {Attack: 208, Defense: 52, HP: 1175, Overlimit: 93},
		50:  {Attack: 247, Defense: 62, HP: 1399, Overlimit: 109},
		60:  {Attack: 287, Defense: 72, HP: 1623, Overlimit: 125},
		70:  {Attack: 326, Defense: 82, HP: 1848, Overlimit: 142},
		80:  {Attack: 366, Defense: 92, HP: 2072, Overlimit: 158},
		90:  {Attack: 405, Defense: 102, HP: 2296, Overlimit: 174},
		100: {Attack: 445, Defense: 112, HP: 2520, Overlimit: 190},
	},
	Skills: map[string][]float64{
		"attackPercent": attackPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
