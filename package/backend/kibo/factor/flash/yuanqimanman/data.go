package yuanqimanman

import "maple/combat"

const (
	ID               = "yuanqimanman"
	name             = "元气满满"
	skillID          = 533803
	key              = "flash." + ID
	intervalMS       = 8_000
	healMaxHPPercent = 15.5
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "每 8 秒为自身和搭档各恢复其生命上限的 15.5%。",
	Values: map[string]float64{
		"intervalMs":       intervalMS,
		"healMaxHPPercent": healMaxHPPercent,
	},
}
