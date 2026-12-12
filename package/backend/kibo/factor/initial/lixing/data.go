package lixing

import "maple/combat"

const (
	ID                 = "lixing"
	name               = "理性"
	skillID            = 532091
	key                = "initial." + ID
	hpThresholdPercent = 50
	healMaxHPPercent   = 6.6
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身生命值低于50%时，友方全体恢复6.6%生命值上限的生命值。每场战斗仅可触发1次。",
	Values: map[string]float64{
		"hpThresholdPercent": hpThresholdPercent,
		"healMaxHPPercent":   healMaxHPPercent,
	},
}
