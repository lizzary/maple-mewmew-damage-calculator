package quanshenguanzhu

import "maple/combat"

const (
	ID               = "quanshenguanzhu"
	name             = "全神贯注"
	skillID          = 533819
	key              = "flash." + ID
	moveSpeedPercent = -20
	critRatePercent  = 17
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身移速 -20%、暴击率 +17%。",
	Values: map[string]float64{
		"moveSpeedPercent": moveSpeedPercent,
		"critRatePercent":  critRatePercent,
	},
}
