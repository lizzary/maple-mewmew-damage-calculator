package chaofan

import "maple/combat"

const (
	ID              = "chaofan"
	name            = "超凡"
	skillID         = 533825
	key             = "flash." + ID
	hpBonusPercent  = 3
	critRatePercent = 8
	overlimitFlat   = 300
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身生命上限 +3%、暴击率 +8%、超限强度 +300 点。",
	Values: map[string]float64{
		"hpBonusPercent":  hpBonusPercent,
		"critRatePercent": critRatePercent,
		"overlimitFlat":   overlimitFlat,
	},
}
