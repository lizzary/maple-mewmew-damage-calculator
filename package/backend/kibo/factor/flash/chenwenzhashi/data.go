package chenwenzhashi

import "maple/combat"

const (
	ID                     = "chenwenzhashi"
	name                   = "沉稳扎实"
	key                    = "flash." + ID
	signatureDamagePercent = -7.5
	breakEfficiencyPercent = 250
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, New: newCard,
	Description: "自身特技伤害 -7.5%，架势破坏效率 +250%。",
	Values: map[string]float64{
		"signatureDamagePercent": signatureDamagePercent,
		"breakEfficiencyPercent": breakEfficiencyPercent,
	},
}
