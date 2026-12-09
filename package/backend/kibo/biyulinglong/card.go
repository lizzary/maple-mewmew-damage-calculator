package biyulinglong

import (
	"maple/combat"
)

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "biyulinglong.crit", Name: "心眼", Target: "self", KiboOnly: true, CritDamage: .22})
	case "kibo":
		// 满血木桩轴中奇波的生命始终高于 80%。
		ctx.Buff(combat.Buff{Key: "biyulinglong.break", Name: "碧灵激流", Target: "self", KiboOnly: true, BreakEfficiency: .25, DurationMS: 16000})
	}
}
