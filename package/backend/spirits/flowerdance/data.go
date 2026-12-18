package flowerdance

import (
	"maple/combat"
	"maple/spirits/public"
)

const (
	maxStacks           = 3
	stackDurationMS     = 4000
	overlimitDurationMS = 8000
	strengthIntervalMS  = 10 // 19005700.triggerInv
)

// Soul essence 10122, skill 1900570 (stars 1–5, in percent).
var (
	overlimitPercent    = []float64{20, 25, 30, 35, 40}
	critPercentPerStack = []float64{6.5, 8.13, 9.75, 11.38, 13}
)

var Definition = public.Starred(combat.Gear{
	ID: "flowerdance", Name: "花之舞", Role: "猛攻", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {HP: 430, Attack: 78, Defense: 18, Overlimit: 41},
		10:  {HP: 718, Attack: 130, Defense: 30, Overlimit: 63},
		20:  {HP: 1038, Attack: 187, Defense: 43, Overlimit: 86},
		30:  {HP: 1358, Attack: 245, Defense: 56, Overlimit: 109},
		40:  {HP: 1679, Attack: 303, Defense: 69, Overlimit: 132},
		50:  {HP: 1999, Attack: 361, Defense: 82, Overlimit: 155},
		60:  {HP: 2319, Attack: 419, Defense: 95, Overlimit: 178},
		70:  {HP: 2639, Attack: 477, Defense: 109, Overlimit: 201},
		80:  {HP: 2960, Attack: 534, Defense: 122, Overlimit: 224},
		90:  {HP: 3280, Attack: 592, Defense: 135, Overlimit: 247},
		100: {HP: 3600, Attack: 650, Defense: 148, Overlimit: 270},
	},
	Skills: map[string][]float64{
		"overlimitPercent":             overlimitPercent,
		"overlimitCritPercentPerStack": critPercentPerStack,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
