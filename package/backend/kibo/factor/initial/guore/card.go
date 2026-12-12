package guore

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key + ".fire", Name: name, Target: "self", KiboOnly: true, Element: "fire", Damage: fireDamagePercent / 100.0},
		{Key: key, Name: name, Target: "self", KiboOnly: true, CritDamage: critDamagePercent / 100.0},
	}
}
