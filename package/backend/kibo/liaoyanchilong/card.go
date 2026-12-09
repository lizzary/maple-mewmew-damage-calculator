package liaoyanchilong

import (
	"maple/combat"
)

type card struct{ critRate, critDamage float64 }

func newCard(level int) combat.Attachment {
	return card{critRate: critRatePercent[level-1] / 100, critDamage: critDamagePercent[level-1] / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		ctx.Buff(combat.Buff{Key: "liaoyanchilong.crit", Name: "燎焰", Target: "self", KiboOnly: !ctx.HasElement("fire"), CritRate: c.critRate, CritDamage: c.critDamage, DurationMS: 16000})
	}
	// 龙族血脉和龙炎只改变奇波自身面板及特技伤害。
}
