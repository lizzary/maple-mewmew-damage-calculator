package sleeptight

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "equip" && sig.Slot == ctx.Slot() && sig.Build.Kibo != nil {
		// 19007702 的目标 13 只取自己的奇波，不限制伤害动作。
		ctx.Buff(combat.Buff{Key: "sleeptight.kibo", Name: "安睡吧，宝贝", Target: "self", KiboOnly: true, Damage: kiboDamagePercent[c.grade] / 100})
	}
}
