package wenjian

import "maple/combat"

const (
	ID             = "wenjian"
	name           = "稳健"
	skillID        = 532064
	key            = "initial." + ID
	intervalMS     = 10_000
	attackPercent  = 10
	defensePercent = 10
	durationMS     = 5_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "每10秒，自身攻击力提高10%，防御力提高10%，持续5秒。",
	Values: map[string]float64{
		"intervalMs":     intervalMS,
		"attackPercent":  attackPercent,
		"defensePercent": defensePercent,
		"durationMs":     durationMS,
	},
}
