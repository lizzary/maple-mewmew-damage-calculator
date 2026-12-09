package deepclean

import "maple/combat"

type card struct{}

func (*card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "markConsume" || sig.Slot != ctx.Slot() || (sig.Element != "thunder" && sig.Element != "dark") {
		return
	}
	switch sig.Action {
	case combat.Heavy:
		ctx.Buff(combat.Buff{
			Key: "deepclean.break", Name: "彻底清理！·架势破坏", Target: "self",
			DurationMS: durationMS, BreakEfficiency: breakPercent / 100.0,
		})
	case combat.Q:
		ctx.Buff(combat.Buff{
			Key: "deepclean.critRate", Name: "彻底清理！·全队暴击率", Target: "team",
			DurationMS: durationMS, CritRate: critPercent / 100.0,
		})
	}
}
