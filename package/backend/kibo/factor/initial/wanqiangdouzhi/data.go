package wanqiangdouzhi

import "maple/combat"

const (
	ID                 = "wanqiangdouzhi"
	name               = "顽强斗志"
	skillID            = 536028
	key                = "initial." + ID
	hpThresholdPercent = 50
	attackPercent      = 28.5
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身生命值低于50%时，攻击力提高28.5%。",
	Values: map[string]float64{
		"hpThresholdPercent": hpThresholdPercent,
		"attackPercent":      attackPercent,
	},
}
