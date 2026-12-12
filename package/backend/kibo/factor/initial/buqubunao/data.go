package buqubunao

import "maple/combat"

const (
	ID                  = "buqubunao"
	name                = "不屈不挠"
	skillID             = 532097
	key                 = "initial." + ID
	hpThresholdPercent  = 50
	healingBonusPercent = 40
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身生命值低于50%时，造成的治疗效果提高40%。",
	Values: map[string]float64{
		"hpThresholdPercent":  hpThresholdPercent,
		"healingBonusPercent": healingBonusPercent,
	},
}
