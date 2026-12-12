package mianmianjudao

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", KiboOnly: true, Attack: attackPercent / 100.0, Defense: defensePercent / 100.0, HPBonus: hpBonusPercent / 100.0, BreakEfficiency: breakEfficiencyPercent / 100.0},
	}
}
