package chengcherushui

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", KiboOnly: true, Element: "water", Damage: waterDamagePercent / 100.0},
	}
}
