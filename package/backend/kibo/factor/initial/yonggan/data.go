package yonggan

import "maple/combat"

const (
	ID              = "yonggan"
	name            = "勇敢"
	key             = "initial." + ID
	critRatePercent = 20
)

var Definition = combat.Factor{
	ID: ID, Name: name, New: newCard,
	Description: "自身奇波特技的暴击率提高20%。",
	Values: map[string]float64{
		"critRatePercent": critRatePercent,
	},
}
