package yukuai

import "maple/combat"

const (
	ID                     = "yukuai"
	name                   = "愉快"
	skillID                = 532046
	key                    = "initial." + ID
	overlimitDamagePercent = 100
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "敌方架势被破坏时，自身造成的超限伤害提高100%。",
	Values: map[string]float64{
		"overlimitDamagePercent": overlimitDamagePercent,
	},
}
