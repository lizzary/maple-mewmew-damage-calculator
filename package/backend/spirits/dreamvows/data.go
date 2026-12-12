package dreamvows

import (
	"maple/combat"
	"maple/spirits/public"
)

const (
	maxStacks  = 5
	durationMS = 20000
	intervalMS = 2800
)

// Soul essence 10083, skill 1901000 (stars 1–5, in percent).
var attackPercentPerStack = []float64{4.4, 5.5, 6.6, 7.7, 8.8}

var Definition = public.Starred(combat.Gear{
	ID: "dreamvows", Name: "一梦千约", Role: "增幅", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 76, Defense: 21, HP: 417, Overlimit: 41},
		10:  {Attack: 127, Defense: 35, HP: 697, Overlimit: 63},
		20:  {Attack: 183, Defense: 50, HP: 1007, Overlimit: 86},
		30:  {Attack: 240, Defense: 65, HP: 1318, Overlimit: 109},
		40:  {Attack: 296, Defense: 81, HP: 1628, Overlimit: 132},
		50:  {Attack: 353, Defense: 96, HP: 1939, Overlimit: 155},
		60:  {Attack: 409, Defense: 111, HP: 2250, Overlimit: 178},
		70:  {Attack: 466, Defense: 127, HP: 2560, Overlimit: 201},
		80:  {Attack: 522, Defense: 142, HP: 2871, Overlimit: 224},
		90:  {Attack: 579, Defense: 158, HP: 3181, Overlimit: 247},
		100: {Attack: 635, Defense: 173, HP: 3492, Overlimit: 270},
	},
	Skills: map[string][]float64{
		"attackPercentPerStack": attackPercentPerStack,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
