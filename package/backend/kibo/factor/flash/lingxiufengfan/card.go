package lingxiufengfan

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.OnEquip{
		{Key: key, Name: name, Target: "team", Attack: attackPercent / 100.0, Damage: damagePercent / 100.0},
	}
}
