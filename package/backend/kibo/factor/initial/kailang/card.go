package kailang

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "team", Attack: attackPercent / 100.0, CritRate: critRatePercent / 100.0, CritDamage: critDamagePercent / 100.0},
	}
}
