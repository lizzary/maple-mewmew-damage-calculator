package maoxianjia

import "maple/combat"

const (
	ID                     = "maoxianjia"
	name                   = "冒险家"
	skillID                = 533801
	key                    = "flash." + ID
	hpThresholdPercent     = 100
	defenseFlat            = -75
	elementalDamagePercent = 40
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "满血时自身防御力 -75 点、全属性伤害 +40%。",
	Values: map[string]float64{
		"hpThresholdPercent":     hpThresholdPercent,
		"defenseFlat":            defenseFlat,
		"elementalDamagePercent": elementalDamagePercent,
	},
}
