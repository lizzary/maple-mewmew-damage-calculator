package leilifengxing

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.OnEquip{
		{Key: key, Name: name, Target: "self", Attack: attackPercent / 100.0, CooldownReduction: cooldownReductionPercent / 100.0},
	}
}
