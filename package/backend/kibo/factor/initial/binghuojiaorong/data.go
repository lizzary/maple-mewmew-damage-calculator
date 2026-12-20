package binghuojiaorong

import "maple/combat"

const (
	ID              = "binghuojiaorong"
	name            = "冰火交融"
	key             = "initial." + ID
	critRatePercent = 7
	attackPercent   = 7
)

var Definition = combat.Factor{
	ID: ID, Name: name, New: newCard,
	Description: "拥有火印记时，自身暴击率提高7%。拥有冰印记时，自身攻击力提高7%。",
	Values: map[string]float64{
		"critRatePercent": critRatePercent,
		"attackPercent":   attackPercent,
	},
}
