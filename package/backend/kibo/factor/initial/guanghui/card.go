package guanghui

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", KiboOnly: true, Element: "light", Damage: lightDamagePercent / 100.0},
	}
}
