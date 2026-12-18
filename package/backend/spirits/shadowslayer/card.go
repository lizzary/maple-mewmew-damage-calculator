package shadowslayer

import "maple/combat"

type card struct {
	grade, stacks int
	next          map[combat.Action]int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != combat.BeforeHit || sig.Slot != ctx.Slot() || sig.Damage <= 0 || sig.Kibo || sig.True || sig.Overlimit {
		return
	}
	// 19006801、19010203、19010206 分别计时。事件 1 在本击结算前检查暗印，不消耗印记。
	var gain int
	switch sig.Action {
	case combat.Heavy:
		gain = 1
	case combat.E:
		gain = 2
	case combat.Q:
		gain = 3
	default:
		return
	}
	now := ctx.Now()
	if now < c.next[sig.Action] || ctx.Marks("dark") < 2 {
		return
	}
	c.next[sig.Action] = now + 3000
	const key = "shadowslayer.blade"
	if !ctx.HasBuff(key) {
		c.stacks = 0
	}
	c.stacks = min(4, c.stacks+gain)
	ctx.Buff(combat.Buff{
		Key: key, Name: "斩尽妖影·利刃", Target: "self", DurationMS: 12000,
		CritRate:   float64(c.stacks) * critPercentPerStack[c.grade] / 100,
		CritDamage: float64(c.stacks) * critDamagePercentPerStack[c.grade] / 100,
	})
}
