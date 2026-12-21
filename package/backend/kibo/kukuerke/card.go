package kukuerke

import (
	"math/rand"

	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	random *rand.Rand
	dance  factor.Stacks
}

func newCard(int) combat.Attachment {
	return &card{}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "markGain" && sig.Count > 0 {
		// 510150201 监听搭档获印，510150202 共享给角色，两个奇波共享参数均为 0。
		ctx.RestoreFixedTeamEnergy("", float64(sig.Count)*markEnergy)
	}
	if factor.OwnDamage(ctx, sig) && !sig.Periodic && sig.CritChance > 0 {
		if c.random == nil {
			c.random = combat.NewRand("kukuerke", ctx.Slot())
		}
		if c.random.Float64() < sig.CritChance {
			ctx.ApplyPeriodic(combat.PeriodicDamage{
				Key: "kibo.wound", Name: "钢尾·裂伤", Status: combat.WoundTarget,
				Hit:        combat.Hit{Kibo: true, Element: "none", Ratio: woundPercent / 100.0},
				DurationMS: woundSeconds * 1000, IntervalMS: 1000, MaxStacks: woundMaxStacks,
			})
		}
	}
	if factor.OwnDamage(ctx, sig) && !sig.Overlimit && sig.Action == combat.Kibo {
		const duration = windDanceSeconds * 1000
		n := c.dance.Add(ctx.Now(), windDanceMaxStacks, duration)
		ctx.Buff(combat.Buff{Key: "kukuerke.dance", Name: "风舞", Target: "self", KiboOnly: true, Attack: n * windDancePercent / 100, DurationMS: duration})
	}
}
