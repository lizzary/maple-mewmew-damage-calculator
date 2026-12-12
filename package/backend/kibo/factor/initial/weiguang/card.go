package weiguang

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", KiboOnly: true, Damage: damagePercent / 100.0, ElementalDamage: elementalDamagePercent / 100.0},
	}
}
