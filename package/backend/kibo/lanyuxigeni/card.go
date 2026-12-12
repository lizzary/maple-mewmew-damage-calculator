package lanyuxigeni

import "maple/combat"

type card struct{ stacks int }

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "lanyuxigeni.break", Name: "羽舞旋击", Target: "self", KiboOnly: true,
		BreakEfficiency: breakEfficiencyPercent / 100.0, DurationMS: durationMS})

	// 水花四溅未限定持续时间，叠满后保持到本场战斗结束。
	const maxStacks = maxWaterDamagePercentBonus / waterDamagePerStackPercent
	if c.stacks < maxStacks {
		c.stacks++
		ctx.Buff(combat.Buff{Key: "lanyuxigeni.splash", Name: "水花四溅", Target: "team", Element: "water",
			Damage: float64(c.stacks) * waterDamagePerStackPercent / 100})
	}
}
