package starseed

import "maple/combat"

type card struct {
	grade  int
	paired bool
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	hero := ctx.Slot()
	switch {
	case sig.Kind == "equip":
		c.paired = sig.Build.Kibo != nil
		return
	case sig.Kind == combat.KiboEnd:
		// 19007606 监听自有奇波，目标 3 为收招时主控，0 为本次收招的奇波。
		hero = ctx.ActiveMember().Slot()
	case sig.Kind == "action" && sig.Action == combat.E:
		// 19007601 给施放者和自己的奇波。
	default:
		return
	}
	b := combat.Buff{Key: "starseed.fire", Name: "星之种", Target: "team", TargetSlot: hero,
		PartnerOnly: true, Unique: true, Element: "fire", Damage: fireDamagePercent[c.grade] / 100, DurationMS: 8000}
	ctx.Buff(b)
	if c.paired {
		b.Key += ".kibo"
		b.TargetSlot, b.PartnerOnly, b.KiboOnly = ctx.Slot(), false, true
		ctx.Buff(b)
	}
}
