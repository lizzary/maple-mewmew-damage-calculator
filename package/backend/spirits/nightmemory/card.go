package nightmemory

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if (sig.Kind != "markGain" && sig.Kind != "markConsume") || (sig.Element != "water" && sig.Element != "light") {
		return
	}
	// 19006501/5 获印时立即判定，19006503 每 200 毫秒检查两种印记都不足两枚。
	// 只在消耗后安排下一次检查，期间重新补足则保留加成。
	const key = "nightmemory.heavy"
	if sig.Kind == "markConsume" {
		if ctx.HasBuff(key) && !enoughMarks(ctx) {
			ctx.After(checkIntervalMS-ctx.Now()%checkIntervalMS, func(ctx combat.Context) {
				if !enoughMarks(ctx) {
					ctx.RemoveBuff(key)
				}
			})
		}
		return
	}
	if !ctx.HasBuff(key) && ctx.Marks(sig.Element) >= 2 {
		ctx.Buff(combat.Buff{
			Key: key, Name: "羽夜的思念·重击", Target: "self",
			Action: combat.Heavy, CritRate: heavyCritPercent[c.grade] / 100, Damage: heavyDamagePercent[c.grade] / 100,
		})
	}
}

func enoughMarks(ctx combat.Context) bool {
	return ctx.Marks("water") >= 2 || ctx.Marks("light") >= 2
}
