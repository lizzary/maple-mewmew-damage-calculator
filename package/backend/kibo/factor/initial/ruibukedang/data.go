package ruibukedang

import "maple/combat"

const (
	ID                        = "ruibukedang"
	name                      = "锐不可当"
	skillID                   = 536026
	key                       = "initial." + ID
	defensePenetrationPercent = 17
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身防御穿透提高17%。",
	Values: map[string]float64{
		"defensePenetrationPercent": defensePenetrationPercent,
	},
}
