package xilingou

import "maple/combat"

type card struct {
	tier int
	cast int
}

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	// 自清洁只驱散奇波及搭档身上的持续伤害，不能清除木桩的中毒或裂伤。
	ctx.AddMarks("water", waterMarks)
	ctx.Buff(combat.Buff{Key: "xilingou.recovery", Name: "潮汐涟漪", Target: "team", Unique: true, OwnerElement: "water",
		HealingReceived: healingReceivedPercent / 100.0, DurationMS: durationMS})
	ctx.Heal(combat.Heal{Name: "潮汐涟漪", Action: combat.Kibo, IncludeKibo: true, Amount: ctx.KiboStats().HP * initialHealMaxHPPercent[c.tier] / 100})
	c.cast++
	cast := c.cast
	for tick := 1; tick <= ticks; tick++ {
		ctx.After(tick*tickMS, func(ctx combat.Context) {
			if c.cast == cast {
				// 周期治疗沿用施放者，每跳重新读取汐灵偶的生命上限。
				ctx.Heal(combat.Heal{Name: "潮汐涟漪·持续", Action: combat.Kibo, IncludeKibo: true, Amount: ctx.KiboStats().HP * healPerTickMaxHPPercent[c.tier] / 100})
			}
		})
	}
}
