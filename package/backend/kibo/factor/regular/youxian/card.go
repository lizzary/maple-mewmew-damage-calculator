package youxian

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard(id string, recharge, hp float64) combat.Attachment {
	return factor.Passive{
		{Key: "regular." + id, Name: name, Target: "self", KiboOnly: true, EnergyRecharge: recharge / 100, HPBonus: hp / 100},
	}
}
