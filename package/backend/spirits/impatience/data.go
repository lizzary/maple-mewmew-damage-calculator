package impatience

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10219, skill 1901110 (stars 1–5, in percent).
var overlimitPercent = []float64{10, 12.5, 15, 17.5, 20}

var Definition = public.Starred(combat.Gear{
	ID: "impatience", Name: "迫不及待", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 66, Defense: 15, HP: 365, Overlimit: 35},
		10:  {Attack: 111, Defense: 25, HP: 610, Overlimit: 54},
		20:  {Attack: 160, Defense: 36, HP: 883, Overlimit: 74},
		30:  {Attack: 209, Defense: 47, HP: 1155, Overlimit: 93},
		40:  {Attack: 259, Defense: 58, HP: 1427, Overlimit: 113},
		50:  {Attack: 308, Defense: 69, HP: 1699, Overlimit: 132},
		60:  {Attack: 358, Defense: 80, HP: 1971, Overlimit: 152},
		70:  {Attack: 407, Defense: 91, HP: 2243, Overlimit: 171},
		80:  {Attack: 456, Defense: 102, HP: 2516, Overlimit: 191},
		90:  {Attack: 506, Defense: 113, HP: 2788, Overlimit: 210},
		100: {Attack: 555, Defense: 124, HP: 3060, Overlimit: 230},
	},
	Skills: map[string][]float64{
		"overlimitPercent": overlimitPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
