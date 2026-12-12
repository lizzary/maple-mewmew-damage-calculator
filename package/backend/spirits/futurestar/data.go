package futurestar

import (
	"maple/combat"
	"maple/spirits/public"
)

const (
	durationMS = 15000
	maxStacks  = 2
)

// Soul essence 10200, skill 1900960 (stars 1–5, in percent).
var attackPercent = []float64{5.4, 6.75, 8.1, 9.45, 10.8}

// 公测 3217420 的灵子 10200。生命加成以小数存储。
var levels = map[int]combat.Stats{
	1:   {HP: 335, Attack: 57, Defense: 13, HPBonus: 0.0338},
	10:  {HP: 560, Attack: 95, Defense: 22, HPBonus: 0.0529},
	20:  {HP: 810, Attack: 138, Defense: 31, HPBonus: 0.0720},
	30:  {HP: 1060, Attack: 180, Defense: 41, HPBonus: 0.0911},
	40:  {HP: 1309, Attack: 222, Defense: 50, HPBonus: 0.1103},
	50:  {HP: 1559, Attack: 265, Defense: 60, HPBonus: 0.1294},
	60:  {HP: 1809, Attack: 307, Defense: 70, HPBonus: 0.1485},
	70:  {HP: 2059, Attack: 350, Defense: 79, HPBonus: 0.1676},
	80:  {HP: 2308, Attack: 392, Defense: 89, HPBonus: 0.1868},
	90:  {HP: 2558, Attack: 435, Defense: 98, HPBonus: 0.2059},
	100: {HP: 2808, Attack: 477, Defense: 108, HPBonus: 0.2250},
}

var Definition = public.Starred(combat.Gear{
	ID: "futurestar", Name: "未来之星", Role: "增幅", Rarity: "紫色",
	Levels: levels,
	Skills: map[string][]float64{
		"attack": attackPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
