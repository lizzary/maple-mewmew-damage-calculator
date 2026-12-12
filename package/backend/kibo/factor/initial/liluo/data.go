package liluo

import "maple/combat"

const (
	ID             = "liluo"
	name           = "利落"
	skillID        = 532058
	key            = "initial." + ID
	attackPercent  = 10
	defensePercent = 10
	durationMS     = 15_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "战斗开始15秒内，自身攻击力提高10%，防御力提高10%。",
	Values: map[string]float64{
		"attackPercent":  attackPercent,
		"defensePercent": defensePercent,
		"durationMs":     durationMS,
	},
}
