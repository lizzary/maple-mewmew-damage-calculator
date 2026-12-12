package lingli

import "maple/combat"

const (
	ID            = "lingli"
	name          = "凌厉"
	skillID       = 532052
	key           = "initial." + ID
	attackPercent = 20
	durationMS    = 8_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身施放奇波特技时，攻击力提高20%，持续8秒。",
	Values: map[string]float64{
		"attackPercent": attackPercent,
		"durationMs":    durationMS,
	},
}
