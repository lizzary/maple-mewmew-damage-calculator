package wreckingking

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == combat.ToughnessBreak && sig.Slot == ctx.Slot() {
		ctx.Buff(combat.Buff{Key: "wreckingking.attack", Name: "破坏大王·全队攻击", Target: "team", Attack: teamAttackPercent[c.grade] / 100, DurationMS: 24000})
	}
}
