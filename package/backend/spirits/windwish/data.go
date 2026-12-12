package windwish

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10084, skill 1900600 (stars 1–5, in percent).
var overlimitPercentPerStack = []float64{3, 3.75, 4.5, 5.25, 6}

var Definition = public.Starred(combat.Gear{
	ID: "windwish", Name: "风语之愿", Rarity: "紫色", Role: "猛攻",
	Levels: map[int]combat.Stats{
		1:   {Attack: 59, Defense: 14, HP: 309, Overlimit: 31},
		10:  {Attack: 98, Defense: 24, HP: 517, Overlimit: 48},
		20:  {Attack: 142, Defense: 35, HP: 748, Overlimit: 66},
		30:  {Attack: 186, Defense: 45, HP: 978, Overlimit: 83},
		40:  {Attack: 229, Defense: 56, HP: 1209, Overlimit: 100},
		50:  {Attack: 273, Defense: 67, HP: 1439, Overlimit: 118},
		60:  {Attack: 317, Defense: 77, HP: 1670, Overlimit: 135},
		70:  {Attack: 361, Defense: 88, HP: 1900, Overlimit: 153},
		80:  {Attack: 404, Defense: 99, HP: 2131, Overlimit: 170},
		90:  {Attack: 448, Defense: 109, HP: 2361, Overlimit: 188},
		100: {Attack: 492, Defense: 120, HP: 2592, Overlimit: 205},
	},
	Skills: map[string][]float64{
		"overlimitPercentPerStack": overlimitPercentPerStack,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
