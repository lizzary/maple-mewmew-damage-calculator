package chenwenzhashi

import "maple/combat"

const (
	ID                     = "chenwenzhashi"
	name                   = "沉稳扎实"
	skillID                = 533814
	key                    = "flash." + ID
	signatureDamagePercent = -7.5
	breakEfficiencyPercent = 250
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身特技伤害 -7.5%，架势破坏效率 +250%。",
	Values: map[string]float64{
		"signatureDamagePercent": signatureDamagePercent,
		"breakEfficiencyPercent": breakEfficiencyPercent,
	},
}
