package sirong

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	stacks  int
	casting bool
}

func newCard(int) combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "markGain" && sig.Count > 0 {
		// 510150202 目标为搭档，shareType=2，仅共享给角色。
		ctx.RestoreFixedTeamEnergy("", float64(sig.Count)*markEnergy)
	}
	if sig.Slot != ctx.Slot() {
		return
	}
	const key = "sirong.beam"
	// 温暖绒毛只匹配普通奇波技能，特技和合击均没有该伤害标签。
	switch sig.Kind {
	case "kibo":
		c.casting = true
	case "hit":
		if c.casting && sig.Action == combat.Kibo && factor.OwnDamage(ctx, sig) && c.stacks < maxAttackStacks {
			c.stacks++
			ctx.Buff(combat.Buff{Key: key, Name: "绒心光线", Target: "self", KiboOnly: true, Attack: float64(c.stacks) * attackPerHitPercent / 100})
		}
	case combat.KiboEnd:
		c.casting = false
		if c.stacks > 0 {
			ctx.RemoveBuff(key)
			c.stacks = 0
		}
	}
}
