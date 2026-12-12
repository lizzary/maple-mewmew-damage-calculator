package dulutraining

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10223, skill 1901150 (stars 1–5, in energy points).
var energy = []float64{1.6, 2, 2.4, 2.8, 3.2}

var Definition = public.Starred(combat.Gear{
	ID: "dulutraining", Name: "嘟噜的自我修养", Rarity: "紫色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 51, Defense: 13, HP: 314, HPBonus: 0.0315},
		10:  {Attack: 86, Defense: 22, HP: 524, HPBonus: 0.0494},
		20:  {Attack: 124, Defense: 32, HP: 758, HPBonus: 0.0672},
		30:  {Attack: 162, Defense: 42, HP: 992, HPBonus: 0.0851},
		40:  {Attack: 201, Defense: 52, HP: 1225, HPBonus: 0.1029},
		50:  {Attack: 239, Defense: 62, HP: 1459, HPBonus: 0.1208},
		60:  {Attack: 277, Defense: 72, HP: 1693, HPBonus: 0.1386},
		70:  {Attack: 315, Defense: 82, HP: 1927, HPBonus: 0.1565},
		80:  {Attack: 354, Defense: 92, HP: 2160, HPBonus: 0.1743},
		90:  {Attack: 392, Defense: 102, HP: 2394, HPBonus: 0.1922},
		100: {Attack: 430, Defense: 112, HP: 2628, HPBonus: 0.21},
	},
	Skills: map[string][]float64{
		"energy": energy,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
