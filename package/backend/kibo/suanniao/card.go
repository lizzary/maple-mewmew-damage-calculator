package suanniao

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct {
	bonus  float64
	poison public.HitDOT
}

func newCard(level int) combat.Attachment {
	return &card{bonus: extraBreakCapPercent[level-1] / 100,
		poison: public.HitDOT{Key: "suanniao.poison", Name: "植物毒素·中毒", Element: "wood",
			Chance: poisonChancePercent / 100.0, Seed: 500897, DurationMS: poisonDurationMS},
	}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	c.poison.OnEvent(ctx, sig)

	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "suanniao.smoke", Name: "充分入味", Target: "enemy",
		Vulnerability: vulnerabilityPercent / 100.0, DurationMS: smokeDurationMS})
	ctx.Buff(combat.Buff{Key: "suanniao.break", Name: "充分入味", Target: "team",
		BreakEfficiency: breakEfficiencyPercent / 100.0, DurationMS: smokeDurationMS})
	ctx.Buff(combat.Buff{Key: "suanniao.extra", Name: "充分入味", Target: "self", KiboOnly: true,
		BreakEfficiency: c.bonus, DurationMS: smokeDurationMS})
}
