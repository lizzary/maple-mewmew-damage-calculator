package jiejian

import "maple/combat"

const (
	ID               = "jiejian"
	name             = "节俭"
	skillID          = 532070
	key              = "initial." + ID
	maxEnergyPercent = 1.2
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "施放奇波技能后，自身恢复能量上限1.2%的能量。",
	Values: map[string]float64{
		"maxEnergyPercent": maxEnergyPercent,
	},
}
