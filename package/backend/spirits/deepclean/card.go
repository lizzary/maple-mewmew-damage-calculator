package deepclean

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "markConsume" || sig.Slot != ctx.Slot() || (sig.Element != "thunder" && sig.Element != "dark") {
		return
	}
	switch sig.Action {
	case combat.Heavy:
		ctx.Buff(combat.Buff{
			Key: "deepclean.break", Name: "彻底清理！·架势破坏", Target: "self",
			DurationMS: durationMS, BreakEfficiency: breakPercent[c.grade] / 100,
		})
	case combat.Q:
		ctx.Buff(combat.Buff{
			Key: "deepclean.critRate", Name: "彻底清理！·全队暴击率", Target: "team",
			DurationMS: durationMS, CritRate: critPercent[c.grade] / 100,
		})
	}
}
