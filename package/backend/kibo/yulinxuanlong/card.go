package yulinxuanlong

import "maple/combat"

type card struct{ stacks, expires int }

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		const bonus = dragonBloodPercent / 100.0
		ctx.Buff(combat.Buff{Key: "yulinxuanlong.blood", Name: "龙族血脉", Target: "self", KiboOnly: true,
			Attack: bonus, Defense: bonus, HPBonus: bonus})
	case "kibo":
		ctx.AddMarks("ice", iceMarks)
		// 冰锥、冰束和引爆按单木桩全中，不产生奇波伤害事件。
		c.chill(ctx, 1+maxBeams+1)
	case "hit":
		if sig.Kibo && sig.Damage > 0 {
			c.chill(ctx, 1)
		}
	}
}

func (c *card) chill(ctx combat.Context, hits int) {
	if ctx.Now() >= c.expires {
		c.stacks = 0
	}
	c.stacks = min(maxStacks, c.stacks+hits)
	c.expires = ctx.Now() + durationMS
	const perStack = (baseIceVulnerabilityPercent + extraIceVulnerabilityCapPercent) / 100
	ctx.Buff(combat.Buff{Key: "yulinxuanlong.chill", Name: "寒冰威压", Target: "enemy", Element: "ice",
		Vulnerability: float64(c.stacks) * perStack, DurationMS: durationMS})

	// 冰冻间隔属于目标，换人或第二只玉鳞玄龙不能绕过。
	const cooldown = "yulinxuanlong.freezeCooldown"
	if c.stacks == maxStacks && !ctx.HasBuff(cooldown) {
		ctx.Buff(combat.Buff{Key: cooldown, Name: "极寒王威·冰冻冷却", Target: "enemy", DurationMS: freezeCooldownMS})
		ctx.Buff(combat.Buff{Key: "yulinxuanlong.freeze", Name: "冰冻", Target: "enemy",
			Status: combat.FrozenTarget, DurationMS: freezeDurationMS})
	}
}
