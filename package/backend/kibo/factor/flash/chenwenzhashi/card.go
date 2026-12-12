package chenwenzhashi

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.OnEquip{
		{Key: key, Name: name, Target: "self", BreakEfficiency: breakEfficiencyPercent / 100.0},
		{Key: key + ".signature", Name: name, Target: "self", Action: combat.Kibo, Damage: signatureDamagePercent / 100.0},
	}
}
