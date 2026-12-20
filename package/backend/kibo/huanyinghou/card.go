package huanyinghou

import (
	"math/rand"

	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	random *rand.Rand
}

func newCard(int) combat.Attachment {
	return &card{}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if factor.OwnDamage(ctx, sig) && !sig.Periodic && sig.CritChance > 0 {
		if c.random == nil {
			c.random = combat.NewRand("huanyinghou", ctx.Slot())
		}
		if c.random.Float64() < sig.CritChance {
			ctx.ApplyPeriodic(combat.PeriodicDamage{
				Key: "kibo.wound", Name: "钢尾·裂伤", Status: combat.WoundTarget,
				Hit:        combat.Hit{Kibo: true, Element: "none", Ratio: woundDamagePerTickPercent / 100.0},
				DurationMS: woundDurationMS, IntervalMS: woundTickMS, MaxStacks: woundMaxStacks,
			})
		}
	}
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "huanyinghou.crit", Name: "环影连击", Target: "self", KiboOnly: true,
		CritDamage: kiboCritDamagePercent / 100.0, DurationMS: durationMS})
	ctx.AddMarks("thunder", thunderMarks)
}
