package mianmianjudao

import "maple/combat"

const (
	ID                     = "mianmianjudao"
	name                   = "面面俱到"
	skillID                = 536023
	key                    = "initial." + ID
	attackPercent          = 6
	defensePercent         = 1.5
	hpBonusPercent         = 1.5
	breakEfficiencyPercent = 6
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身攻击力提高6%，防御力提高1.5%，生命值提高1.5%，架势破坏效率提高6%。",
	Values: map[string]float64{
		"attackPercent":          attackPercent,
		"defensePercent":         defensePercent,
		"hpBonusPercent":         hpBonusPercent,
		"breakEfficiencyPercent": breakEfficiencyPercent,
	},
}
