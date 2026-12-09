package wreckingking

import "maple/combat"

type card struct{}

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "toughnessReset" && sig.Slot == ctx.Slot() {
		ctx.Buff(combat.Buff{Key: "wreckingking.attack", Name: "破坏大王·全队攻击", Target: "team", Attack: teamAttackPercent / 100.0, DurationMS: 24000})
	}
}
