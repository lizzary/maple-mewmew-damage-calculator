package yuqiangzeqiang

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	return factor.OnEquip{
		{Key: key, Name: name, Target: "self", Damage: damagePercent / 100.0, BossOnly: true},
	}
}
