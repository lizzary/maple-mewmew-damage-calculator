package tiezongbazhu

import "maple/combat"

type card struct {
	tier int
}

func newCard(level int) combat.Attachment { return card{tier: level - 1} }

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "tiezongbazhu.horn", Name: "元素之角", Target: "self", KiboOnly: true, ElementalDamage: elementalPercent / 100.0})
	case "kibo":
		ctx.Buff(combat.Buff{Key: "tiezongbazhu.thunder", Name: "霸主奔袭", Target: "team", Unique: true, Element: "thunder", Damage: combat.ScalePercent(baseThunderPercent, perUnit[c.tier], extraThunderCap[c.tier], ctx.KiboBaseStats().Overlimit/100), DurationMS: durationMS})
	}
}
