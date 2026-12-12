package xinjirufen

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.OnEquip{
		{Key: key, Name: name, Target: "self", CooldownReduction: cooldownReductionPercent / 100.0},
	}
}
