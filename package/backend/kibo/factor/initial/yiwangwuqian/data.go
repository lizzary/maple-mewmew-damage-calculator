package yiwangwuqian

import "maple/combat"

const (
	ID             = "yiwangwuqian"
	name           = "一往无前"
	skillID        = 536004
	key            = "initial." + ID
	attackPercent  = 18
	defensePercent = -4.2
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身攻击力提高18%，防御力降低4.2%。",
	Values: map[string]float64{
		"attackPercent":  attackPercent,
		"defensePercent": defensePercent,
	},
}
