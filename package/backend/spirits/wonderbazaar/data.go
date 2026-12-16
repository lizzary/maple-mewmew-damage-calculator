package wonderbazaar

import (
	"maple/combat"
	"maple/spirits/public"
)

// 灵子 10148，技能 1900700。等级面板取 soulessence_value，被动按 skillsub_ele_value 逐星录入。
var critPercentPerStack = []float64{2.1, 2.63, 3.15, 3.68, 4.2}

var Definition = public.Starred(combat.Gear{
	ID: "wonderbazaar", Name: "不思议集市", Role: "爆发", Rarity: "紫色",
	Levels: map[int]combat.Stats{
		1:   {HP: 301, Attack: 53, Defense: 13, CritRate: 0.0263},
		10:  {HP: 503, Attack: 89, Defense: 22, CritRate: 0.0411},
		20:  {HP: 727, Attack: 128, Defense: 32, CritRate: 0.056},
		30:  {HP: 951, Attack: 168, Defense: 42, CritRate: 0.0709},
		40:  {HP: 1175, Attack: 208, Defense: 52, CritRate: 0.0858},
		50:  {HP: 1399, Attack: 247, Defense: 62, CritRate: 0.1006},
		60:  {HP: 1623, Attack: 287, Defense: 72, CritRate: 0.1155},
		70:  {HP: 1848, Attack: 326, Defense: 82, CritRate: 0.1304},
		80:  {HP: 2072, Attack: 366, Defense: 92, CritRate: 0.1453},
		90:  {HP: 2296, Attack: 405, Defense: 102, CritRate: 0.1601},
		100: {HP: 2520, Attack: 445, Defense: 112, CritRate: 0.175},
	},
	Skills: map[string][]float64{
		"critPercentPerStack": critPercentPerStack,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
