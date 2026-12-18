package onslaught

import (
	"maple/combat"
	"maple/spirits/public"
)

const (
	checkIntervalMS = 1000 // 19010701.triggerParam2
	durationMS      = 8000 // 19010702.time
)

// Soul essence 10239, skill 1901070 (stars 1–5, in percent).
var overlimitPercent = []float64{15, 18.75, 22.5, 26.25, 30}

var Definition = public.Starred(combat.Gear{
	ID: "onslaught", Name: "猛攻对决", Rarity: "金色", Role: "猛攻",
	Levels: map[int]combat.Stats{
		1:   {Attack: 72, Defense: 18, HP: 408, Overlimit: 38},
		10:  {Attack: 120, Defense: 30, HP: 682, Overlimit: 60},
		20:  {Attack: 174, Defense: 44, HP: 986, Overlimit: 82},
		30:  {Attack: 228, Defense: 57, HP: 1291, Overlimit: 103},
		40:  {Attack: 282, Defense: 71, HP: 1595, Overlimit: 125},
		50:  {Attack: 335, Defense: 84, HP: 1899, Overlimit: 147},
		60:  {Attack: 389, Defense: 98, HP: 2203, Overlimit: 168},
		70:  {Attack: 443, Defense: 111, HP: 2507, Overlimit: 190},
		80:  {Attack: 497, Defense: 125, HP: 2812, Overlimit: 212},
		90:  {Attack: 550, Defense: 138, HP: 3116, Overlimit: 233},
		100: {Attack: 604, Defense: 152, HP: 3420, Overlimit: 255},
	},
	Skills: map[string][]float64{
		"overlimitPercent": overlimitPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
