package leibaoshizhe

import "maple/combat"

const (
	ID            = "leibaoshizhe"
	name          = "雷暴使者"
	skillID       = 536016
	key           = "initial." + ID
	attackPercent = 13.5
	durationMS    = 16_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "获得雷印记时，自身攻击力提高13.5%，持续16秒。",
	Values: map[string]float64{
		"attackPercent": attackPercent,
		"durationMs":    durationMS,
	},
}
