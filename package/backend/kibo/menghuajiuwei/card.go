package menghuajiuwei

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct {
	bonds, expires int
	burn           public.HitDOT
}

func newCard(int) combat.Attachment {
	return &card{burn: public.Ignition("menghuajiuwei.burn", 500611)}
}
func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	c.burn.OnEvent(ctx, sig)
	if sig.Slot != ctx.Slot() || (sig.Kind != "kibo" && sig.Kind != combat.KiboSkill) {
		return
	}
	// 九团火焰的命中伤害略去；团队共享的特技火印记在瞬发时结算一次。
	gain := 1
	if sig.Kind == "kibo" {
		ctx.AddMarks("fire", 1)
		gain = bondPerCast
	}
	if ctx.Now() >= c.expires {
		c.bonds = 0
	}
	c.bonds = min(c.bonds+gain, maxBonds)
	c.expires = ctx.Now() + bondDurationMS
	bonus := float64(c.bonds) * (baseFirePercent + extraFireCapPercent)
	if c.bonds == maxBonds {
		bonus += fullBondsBonusPercent
	}
	// 原生特技与特性都描述「缘」；一次施放只计一组三层，同组一起刷新和到期。
	ctx.Buff(combat.Buff{Key: "menghuajiuwei.bonds", Name: "缘聚", Target: "team", Element: "fire", Damage: bonus / 100, DurationMS: bondDurationMS})
}
