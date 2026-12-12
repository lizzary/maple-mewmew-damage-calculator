package leiyujiaojia

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key + ".water", Name: name, Target: "self", KiboOnly: true, Element: "water", Damage: waterDamagePercent / 100.0},
		{Key: key + ".thunder", Name: name, Target: "self", KiboOnly: true, Element: "thunder", Damage: thunderDamagePercent / 100.0},
	}
}
