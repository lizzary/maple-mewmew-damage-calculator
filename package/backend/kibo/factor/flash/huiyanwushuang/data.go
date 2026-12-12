package huiyanwushuang

import "maple/combat"

const (
	ID                = "huiyanwushuang"
	name              = "慧眼无双"
	skillID           = 533806
	key               = "flash." + ID
	critRatePercent   = 8
	critDamagePercent = 20
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "友方奇波暴击率 +8%、暴击伤害 +20%，同名不叠加。",
	Values: map[string]float64{
		"critRatePercent":   critRatePercent,
		"critDamagePercent": critDamagePercent,
	},
}
