package tiezongbazhu

import "maple/combat"

type card struct {
	thunderBonus float64
}

func newCard(level int) combat.Attachment {
	return card{thunderBonus: (baseThunderPercent + extraThunderCap[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "tiezongbazhu.horn", Name: "元素之角", Target: "self", KiboOnly: true, ElementalDamage: elementalPercent / 100.0})
	case "kibo":
		ctx.Buff(combat.Buff{Key: "tiezongbazhu.thunder", Name: "霸主奔袭", Target: "team", Element: "thunder", Damage: c.thunderBonus, DurationMS: durationMS})
	}
}
