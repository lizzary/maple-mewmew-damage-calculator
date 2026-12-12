package wenrou

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.Passive{
		{Key: key, Name: name, Target: "self", KiboOnly: true, Action: combat.Kibo, HealingBonus: healingBonusPercent / 100.0},
	}
}
