package moonritual

import "maple/combat"

type card struct {
	grade  int
	stacks int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "markConsume":
		if sig.Element == "fire" && !sig.Kibo && sig.Action != combat.Kibo {
			ctx.Buff(combat.Buff{
				Key: "moonritual.critRate", Name: "月下秘仪·普攻暴击率", Target: "self",
				DurationMS: critDurationMS, Action: combat.Light, CritRate: lightCritPercent[c.grade] / 100,
			})
		}
	case "action":
		// 19002401 监听事件 6，普攻结束后才增加暴伤层数。
		if sig.Action == combat.Light {
			const key = "moonritual.critDamage"
			if !ctx.HasBuff(key) {
				c.stacks = 0
			}
			c.stacks = min(maxStacks, c.stacks+1)
			ctx.Buff(combat.Buff{
				Key: key, Name: "月下秘仪·普攻暴击伤害", Target: "self",
				DurationMS: stackDurationMS, Action: combat.Light, CritDamage: float64(c.stacks) * lightCritDamagePercentPerStack[c.grade] / 100,
			})
		}
	}
}
