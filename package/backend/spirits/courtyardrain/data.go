package courtyardrain

import (
	"maple/combat"
	"maple/spirits/public"
)

// 灵子 10086，技能 1900690。等级面板取 soulessence_value，被动按 skillsub_ele_value 逐星录入。
var critPercent = []float64{15, 18.75, 22.5, 26.25, 30}

var Definition = public.Starred(combat.Gear{
	ID: "courtyardrain", Name: "庭有时雨", Role: "爆发", Rarity: "紫色",
	Levels: map[int]combat.Stats{
		1:   {HP: 322, Attack: 59, Defense: 13, CritDamage: 0.0563},
		10:  {HP: 539, Attack: 98, Defense: 22, CritDamage: 0.0881},
		20:  {HP: 779, Attack: 142, Defense: 31, CritDamage: 0.12},
		30:  {HP: 1019, Attack: 186, Defense: 41, CritDamage: 0.1519},
		40:  {HP: 1259, Attack: 229, Defense: 50, CritDamage: 0.1838},
		50:  {HP: 1499, Attack: 273, Defense: 60, CritDamage: 0.2156},
		60:  {HP: 1739, Attack: 317, Defense: 70, CritDamage: 0.2475},
		70:  {HP: 1980, Attack: 361, Defense: 79, CritDamage: 0.2794},
		80:  {HP: 2220, Attack: 404, Defense: 89, CritDamage: 0.3113},
		90:  {HP: 2460, Attack: 448, Defense: 98, CritDamage: 0.3431},
		100: {HP: 2700, Attack: 492, Defense: 108, CritDamage: 0.375},
	},
	Skills: map[string][]float64{
		"critPercent": critPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
