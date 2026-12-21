package yuqiangzeqiang

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	// 533811 将出伤监听 533811001 注入搭档（直接目标 7），533811002 给监听者自身。
	return factor.OnEquip{
		{Key: key, Name: name, Target: "self", PartnerOnly: true, Damage: damagePercent / 100.0, BossOnly: true},
	}
}
