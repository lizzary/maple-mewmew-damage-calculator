package menghuajiuwei

import "maple/combat"

type card struct{ bonds, expires int }

func newCard(int) combat.Attachment { return &card{} }
func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	// 九团火焰的命中伤害略去；团队共享的特技火印记在瞬发时结算一次。
	ctx.AddMarks("fire", 1)
	if ctx.Now() >= c.expires {
		c.bonds = 0
	}
	c.bonds = min(c.bonds+bondPerCast, maxBonds)
	c.expires = ctx.Now() + bondDurationMS
	bonus := float64(c.bonds) * (baseFirePercent + extraFireCapPercent)
	if c.bonds == maxBonds {
		bonus += fullBondsBonusPercent
	}
	// 原生特技与特性都描述「缘」；一次施放只计一组三层，同组一起刷新和到期。
	ctx.Buff(combat.Buff{Key: "menghuajiuwei.bonds", Name: "缘聚", Target: "team", Element: "fire", Damage: bonus / 100, DurationMS: bondDurationMS})
}
