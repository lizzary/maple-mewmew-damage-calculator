package liyahu

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "liyahu.fang", Name: "獠牙", Target: "self", KiboOnly: true, Requires: combat.BrokenTarget, CritDamage: brokenCritDamagePercent / 100.0})
	case "kibo":
		ctx.Buff(combat.Buff{Key: "liyahu.crit", Name: "冰牙横扫", Target: "self", KiboOnly: true, CritRate: critPercent / 100.0, DurationMS: buffDurationMS})
	}
}
