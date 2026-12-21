package yingxiangli

import (
	"maple/combat"
	"maple/kibo/factor"
)

func newCard() combat.Attachment {
	// 533805001 的队伍标签 1000 和接收掩码同时允许角色和奇波。
	// 533805002 还要求技能标签 14，只增强奇波特技。
	return factor.Passive{
		{Key: key, Name: name, Target: "team", Unique: true, CooldownReduction: cooldownReductionPercent / 100.0},
		{Key: key + ".signature", Name: name, Target: "team", Unique: true, KiboOnly: true, Action: combat.Kibo, Damage: signatureDamagePercent / 100.0},
	}
}
