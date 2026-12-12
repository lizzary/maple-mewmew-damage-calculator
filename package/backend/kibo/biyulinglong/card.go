package biyulinglong

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		public.DragonBlood(ctx, "biyulinglong.blood")
		ctx.Buff(combat.Buff{Key: "biyulinglong.crit", Name: "心眼", Target: "self", KiboOnly: true, CritDamage: critDamagePercent / 100.0})
	case "kibo":
		if ctx.KiboHPFraction() <= hpThresholdPercent/100.0 {
			return
		}
		ctx.Buff(combat.Buff{Key: "biyulinglong.break", Name: "碧灵激流", Target: "self", KiboOnly: true, BreakEfficiency: breakPercent / 100.0, DurationMS: 16000})
	}
}
