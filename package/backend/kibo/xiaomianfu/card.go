package xiaomianfu

import (
	"math/rand"

	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	tier   int
	random *rand.Rand
}

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if factor.OwnDamage(ctx, sig) && !sig.Periodic {
		if c.random == nil {
			c.random = combat.NewRand("xiaomianfu", ctx.Slot())
		}
		if c.random.Float64() < curseChancePercent/100.0 {
			ctx.ApplyPeriodic(combat.PeriodicDamage{
				Key: "kibo.curse", Name: "强酸体液·诅咒", Status: combat.DOTTarget,
				Hit:        combat.Hit{Kibo: true, Element: "none", Ratio: curseDamagePerTickPercent / 100.0},
				DurationMS: curseDurationMS, IntervalMS: curseTickMS, MaxStacks: curseMaxStacks, BlockReapply: true, FinalRatio: curseFinalDamagePercent / 100.0,
			})
		}
	}
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	attack := combat.ScalePercent(baseAttackPercent, extraAttackPer100AttackPercent[c.tier], extraAttackCapPercent[c.tier], ctx.KiboBaseStats().Attack/100)
	// 500181014 仅有角色轨 3（暗属性 512），没有奇波轨 4。
	ctx.Buff(combat.Buff{Key: "xiaomianfu.attack", Name: "汹涌音波", Target: "team", Unique: true, PartnerOnly: true, OwnerElement: "dark",
		Attack: attack, DurationMS: durationMS})
	ctx.AddMarks("dark", darkMarks)
}
