package public

import "maple/combat"

// WarmHealer combines 暖绒绒 with periodic healing. The first tick follows a full interval.
type WarmHealer struct {
	Name, Mark    string
	TickMS, Ticks int
	PartnerOnly   bool
	cast          int
}

func (c *WarmHealer) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		Warmth(ctx)
	case "kibo":
		if c.Mark != "" {
			ctx.AddMarks(c.Mark, 1)
		}
		heal := combat.Heal{Name: c.Name, Action: combat.Kibo, Amount: combat.Missing}
		if c.PartnerOnly {
			heal.TargetSlot = ctx.Slot()
		}
		c.cast++
		cast := c.cast
		for tick := 1; tick <= c.Ticks; tick++ {
			ctx.After(tick*c.TickMS, func(ctx combat.Context) {
				if c.cast == cast {
					ctx.Heal(heal)
				}
			})
		}
	}
}
