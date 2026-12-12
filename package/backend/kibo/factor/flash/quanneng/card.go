package quanneng

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.OnEquip{
		{Key: key, Name: name, Target: "self", ElementalDamage: elementalDamagePercent / 100.0, Reduction: reductionPercent / 100.0},
	}
}
