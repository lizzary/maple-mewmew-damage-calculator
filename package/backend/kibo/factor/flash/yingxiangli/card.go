package yingxiangli

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.OnEquip{
		{Key: key, Name: name, Target: "team", CooldownReduction: cooldownReductionPercent / 100.0},
		{Key: key + ".signature", Name: name, Target: "team", Action: combat.Kibo, Damage: signatureDamagePercent / 100.0},
	}
}
