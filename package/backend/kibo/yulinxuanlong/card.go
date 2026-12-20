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
		ctx.Buff(combat.Buff{Key: "yulinxuanlong.blood", Name: "龙族血脉", Target: "self", KiboOnly: true, Attack: bonus, Defense: bonus, HPBonus: bonus})
	case "kibo":
		ctx.AddMarks("ice", iceMarks)
	case "hit":
		if sig.Kibo && sig.Damage > 0 {
			c.chill(ctx)
		}
	}
}

func (c *card) chill(ctx combat.Context) {
	if ctx.Now() >= c.expires {
		c.stacks = 0
	}
	c.stacks = min(maxStacks, c.stacks+1)
	c.expires = ctx.Now() + durationMS
	// 原生公式对负的抗性变化取最小值。转成正的易伤后取较大值。
	perStack := max(extraIceVulnerabilityCapPercent, baseIceVulnerabilityPercent+extraIceVulnerabilityPer100OverlimitPercent*ctx.KiboBaseStats().Overlimit/100) / 100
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
