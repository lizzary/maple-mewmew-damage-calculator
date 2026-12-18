package farmingtime

import (
	"maple/combat"
	"maple/spirits/public"
)

const maxStacks = 10 // 19007805.combineNumber

// Soul essence 10216, skill 1900780 (stars 1–5, in percent).
// 护盾按战斗表的万分比结算，技能文案只显示一位小数。
var shieldPercent = []float64{6.5, 8.13, 9.75, 11.38, 13}

// 客户端 3217420，灵子 10216。HPBonus 为生命加成的小数值。
var levels = map[int]combat.Stats{
	1:   {Attack: 53, Defense: 12, HP: 314, HPBonus: 0.0315},
	10:  {Attack: 89, Defense: 20, HP: 524, HPBonus: 0.0494},
	20:  {Attack: 128, Defense: 29, HP: 758, HPBonus: 0.0672},
	30:  {Attack: 168, Defense: 38, HP: 992, HPBonus: 0.0851},
	40:  {Attack: 208, Defense: 47, HP: 1225, HPBonus: 0.1029},
	50:  {Attack: 247, Defense: 56, HP: 1459, HPBonus: 0.1208},
	60:  {Attack: 287, Defense: 64, HP: 1693, HPBonus: 0.1386},
	70:  {Attack: 326, Defense: 73, HP: 1927, HPBonus: 0.1565},
	80:  {Attack: 366, Defense: 82, HP: 2160, HPBonus: 0.1743},
	90:  {Attack: 405, Defense: 91, HP: 2394, HPBonus: 0.1922},
	100: {Attack: 445, Defense: 100, HP: 2628, HPBonus: 0.21},
}

var Definition = public.Starred(combat.Gear{
	ID: "farmingtime", Name: "耕种之时", Rarity: "紫色",
	Levels: levels,
	Skills: map[string][]float64{
		"shieldPercent": shieldPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
