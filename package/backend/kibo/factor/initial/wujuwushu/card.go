package wujuwushu

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", PartnerOnly: true, Element: "wind", Damage: windDamagePercent / 100.0},
		{Key: key + ".kibo", Name: name, Target: "self", KiboOnly: true, Element: "wind", Damage: windDamagePercent / 100.0},
	}
}
