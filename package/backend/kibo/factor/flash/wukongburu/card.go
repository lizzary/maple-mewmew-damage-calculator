package wukongburu

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.OnEquip{
		{Key: key, Name: name, Target: "self", DefensePenetration: defensePenetrationPercent / 100.0},
	}
}
