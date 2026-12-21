package desserttime

import "maple/combat"

type card struct {
	grade      int
	guardUntil int
	guardReady int
	windReady  int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "guard":
		// 19003201 检查格挡成功标记 62，普通木桩轴不产生该事件。
		if sig.Slot == ctx.Slot() && ctx.Now() >= c.guardReady {
			c.guardReady = ctx.Now() + guardIntervalMS
			c.guardUntil = ctx.Now() + guardWindowMS
		}
	case "markGain":
		if sig.Element == "wind" && sig.Count > 0 && ctx.Now() < c.guardUntil && ctx.Now() >= c.windReady {
			c.windReady = ctx.Now() + windIntervalMS
			ctx.Buff(combat.Buff{Key: "desserttime.attack", Name: "甜点时光", Target: "team", PartnerOnly: true, Unique: true, DurationMS: 16000, Attack: teamAttackPercent[c.grade] / 100})
		}
	}
}
