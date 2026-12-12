package public

import (
	"maple/combat"
	"maple/kibo/factor"
)

// WildBite converts damage to a fraction of the kibo's own HP, not its partner's.
type WildBite struct {
	BaseHP            []float64
	WindMarksConsumed int
	hp                float64
}

const LifeStealPercent = 7

func (c *WildBite) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		c.hp = LevelStat(sig.Build.Kibo, c.BaseHP)
	case "kibo":
		if c.WindMarksConsumed > 0 {
			ctx.ConsumeMarks("wind", c.WindMarksConsumed)
		}
	case "hit":
		if factor.OwnDamage(ctx, sig) && c.hp > 0 && ctx.KiboHPFraction() < 1 {
			ctx.SetKiboHPFraction("野性撕咬", ctx.KiboHPFraction()+sig.Damage*LifeStealPercent/100/c.hp)
		}
	}
}
