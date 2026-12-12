package yuehua

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "team", Unique: true, Element: "light", Damage: lightDamagePercent / 100.0},
	}
}
