package flowerdance

import "maple/combat"

type card struct {
	grade, stacks int
	nextStrength  int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case combat.BeforeHit:
		// 19005700 只匹配风涡 796 和暴晒 997，排除光印记附伤 951。
		if !sig.Kibo && sig.Damage > 0 && sig.Overlimit && !sig.SecondaryOverlimit &&
			(sig.Element == "wind" || sig.Element == "light") && ctx.Now() >= c.nextStrength {
			c.nextStrength = ctx.Now() + strengthIntervalMS
			ctx.Buff(combat.Buff{
				Key: "flowerdance.overlimit", Name: "花之舞·超限强度", Target: "self",
				DurationMS: overlimitDurationMS, Overlimit: overlimitPercent[c.grade] / 100,
			})
		}
	case "cast":
		// 文案写“施放后”，19005706/7 均监听施放事件 5，覆盖本招的引爆。
		const key = "flowerdance.stacks"
		switch sig.Action {
		case combat.Light:
			if !ctx.HasBuff(key) {
				c.stacks = 0
			}
			c.stacks = min(maxStacks, c.stacks+1)
		case combat.E, combat.Q:
			c.stacks = maxStacks
		default:
			return
		}
		// Reapplying 花舞 refreshes the shared four-second stack timer.
		ctx.Buff(combat.Buff{
			Key: key, Name: "花舞", Target: "self", DurationMS: stackDurationMS,
			OverlimitCritRate: float64(c.stacks) * critPercentPerStack[c.grade] / 100,
		})
	}
}
