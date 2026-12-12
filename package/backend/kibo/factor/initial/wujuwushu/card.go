package wujuwushu

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", Element: "wind", Damage: windDamagePercent / 100.0},
	}
}
