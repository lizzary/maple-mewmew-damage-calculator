package mokongqiu

import "maple/combat"

type card struct{ tier int }

func newCard(level int) combat.Attachment {
	return card{tier: level - 1}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Heal(combat.Heal{Name: "摩空速运", Action: combat.Kibo, IncludeKibo: true, Amount: ctx.KiboStats().HP * healKiboMaxHPPercent[c.tier] / 100})
	overlimit := combat.ScalePercent(baseOverlimitPercent, overlimitPer100OverlimitPercent[c.tier], extraOverlimitCap[c.tier], ctx.KiboBaseStats().Overlimit/100)
	ctx.Buff(combat.Buff{Key: "mokongqiu.overlimit", Name: "摩空速运", Target: "team", Unique: true, Overlimit: overlimit, DurationMS: overlimitDurationMS})
	combat.BuffPair(ctx, combat.Buff{Key: "mokongqiu.windPressure", Name: "风压", Element: "wind", Damage: windDamagePercent / 100.0, DurationMS: windDurationMS})
}
