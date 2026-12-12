package quanshenguanzhu

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.OnEquip{
		{Key: key, Name: name, Target: "self", MoveSpeed: moveSpeedPercent / 100.0, CritRate: critRatePercent / 100.0},
	}
}
