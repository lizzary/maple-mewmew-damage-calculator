package deepclean

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19010401/3/4/6 监听事件 2，检查雷/暗引爆（299/499）及其所属动作。
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Kibo || sig.Damage <= 0 || !sig.Overlimit ||
		(sig.Element != "thunder" && sig.Element != "dark") {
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
			Key: "deepclean.critRate", Name: "彻底清理！·全队暴击率", Target: "team", PartnerOnly: true, Unique: true,
			DurationMS: durationMS, CritRate: critPercent[c.grade] / 100,
		})
	}
}
