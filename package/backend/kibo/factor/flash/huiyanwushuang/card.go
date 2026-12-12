package huiyanwushuang

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.OnEquip{
		{Key: key, Name: name, Target: "team", CritRate: critRatePercent / 100.0, CritDamage: critDamagePercent / 100.0},
	}
}
