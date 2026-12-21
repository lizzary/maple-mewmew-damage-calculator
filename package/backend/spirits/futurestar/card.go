package futurestar

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19009601 的触发器 5 在施放时生效，枫糖两段 E 各叠一层。
	if sig.Kind != "cast" || sig.Action != combat.E || sig.Slot != ctx.Slot() {
		return
	}
	// 19009602 的两层由各穿戴者共用，首份决定每层数值。
	ctx.Buff(combat.Buff{
		Key: "futurestar.attack", Name: "未来之星", Target: "team", PartnerOnly: true, Unique: true,
		Attack: attackPercent[c.grade] / 100, MaxStacks: maxStacks, DurationMS: durationMS,
	})
}
