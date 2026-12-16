package shadowslayer

import (
	"maple/combat"
	"maple/spirits/public"
)

// 灵子 10164，技能 1900680。等级面板取 soulessence_value，被动按 skillsub_ele_value 逐星录入。
var (
	critPercentPerStack       = []float64{5, 6.25, 7.5, 8.75, 10}
	critDamagePercentPerStack = []float64{14, 17.5, 21, 24.5, 28}
)

var Definition = public.Starred(combat.Gear{
	ID: "shadowslayer", Name: "斩尽妖影", Role: "爆发", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {HP: 430, Attack: 78, Defense: 18, CritDamage: 0.075},
		10:  {HP: 718, Attack: 130, Defense: 30, CritDamage: 0.1175},
		20:  {HP: 1038, Attack: 187, Defense: 43, CritDamage: 0.16},
		30:  {HP: 1358, Attack: 245, Defense: 56, CritDamage: 0.2025},
		40:  {HP: 1679, Attack: 303, Defense: 69, CritDamage: 0.245},
		50:  {HP: 1999, Attack: 361, Defense: 82, CritDamage: 0.2875},
		60:  {HP: 2319, Attack: 419, Defense: 95, CritDamage: 0.33},
		70:  {HP: 2639, Attack: 477, Defense: 109, CritDamage: 0.3725},
		80:  {HP: 2960, Attack: 534, Defense: 122, CritDamage: 0.415},
		90:  {HP: 3280, Attack: 592, Defense: 135, CritDamage: 0.4575},
		100: {HP: 3600, Attack: 650, Defense: 148, CritDamage: 0.5},
	},
	Skills: map[string][]float64{
		"critPercentPerStack":       critPercentPerStack,
		"critDamagePercentPerStack": critDamagePercentPerStack,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade, next: make(map[combat.Action]int)} })
