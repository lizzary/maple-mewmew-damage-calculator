package danshi

import "maple/combat"

const (
	ID                = "danshi"
	name              = "胆识"
	skillID           = 532049
	key               = "initial." + ID
	critRatePercent   = 10
	critDamagePercent = 22.7
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身奇波特技的暴击率提高10%，造成的暴击伤害提高22.7%。",
	Values: map[string]float64{
		"critRatePercent":   critRatePercent,
		"critDamagePercent": critDamagePercent,
	},
}
