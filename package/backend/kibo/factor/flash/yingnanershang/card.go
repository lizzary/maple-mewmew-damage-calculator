package yingnanershang

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.OnEquip{
		{Key: key, Name: name, Target: "self", BreakEfficiency: breakEfficiencyPercent / 100.0, BossOnly: true},
	}
}
