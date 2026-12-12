package yingnanershang

import "maple/combat"

const (
	ID                     = "yingnanershang"
	name                   = "迎难而上"
	skillID                = 533804
	key                    = "flash." + ID
	breakEfficiencyPercent = 52
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "对首领的架势破坏效率 +52%。",
	Values: map[string]float64{
		"breakEfficiencyPercent": breakEfficiencyPercent,
	},
}
