package haoyunchangzai

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "team", Unique: true, CritDamage: critDamagePercent / 100.0},
	}
}
