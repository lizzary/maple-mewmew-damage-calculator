package xilingou

import "maple/combat"

type card struct {
	healPerTick float64
	cast        int
}

func newCard(level int) combat.Attachment {
	return &card{healPerTick: healPerTickMaxHPPercent[level-1] / 100}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	// 自清洁只驱散奇波及搭档身上的持续伤害，不能清除木桩的中毒或裂伤。
	ctx.AddMarks("water", waterMarks)
	ctx.Buff(combat.Buff{Key: "xilingou.recovery", Name: "潮汐涟漪", Target: "team", OwnerElement: "water",
		HealingReceived: healingReceivedPercent / 100.0, DurationMS: durationMS})
	ctx.Heal(combat.Heal{Name: "潮汐涟漪", Action: combat.Kibo, Amount: combat.Missing})
	c.cast++
	cast := c.cast
	for tick := 1; tick <= ticks; tick++ {
		ctx.After(tick*tickMS, func(ctx combat.Context) {
			if c.cast == cast {
				ctx.Heal(combat.Heal{Name: "潮汐涟漪·持续", Action: combat.Kibo, RecipientHPFraction: c.healPerTick})
			}
		})
	}
}
