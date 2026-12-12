package ruibukedang

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", KiboOnly: true, DefensePenetration: defensePenetrationPercent / 100.0},
	}
}
