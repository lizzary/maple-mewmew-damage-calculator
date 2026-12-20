package lanjingci

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	tier    int
	crystal factor.Stacks
}

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "kibo", combat.KiboSkill:
		stacks := c.crystal.Add(ctx.Now(), maxStacks, crystalDurationMS)
		ctx.Buff(combat.Buff{Key: "lanjingci.crystal", Name: "蓄能结晶", Target: "team",
			Overlimit: stacks * overlimitPerStackPercent / 100, DurationMS: crystalDurationMS})
	case "hit":
		// 旋转和爆发不附加蓝结晶。同一时刻命中的冰刺只需刷新一次。
		if sig.Action != combat.Kibo || sig.KiboContact != firstSpikeContact || !factor.OwnDamage(ctx, sig) {
			return
		}
		reduction := combat.ScalePercent(baseAttackReductionPercent, extraAttackReductionPer100AttackPercent[c.tier], extraAttackReductionCapPercent[c.tier], ctx.KiboBaseStats().Attack/100)
		ctx.Buff(combat.Buff{Key: "lanjingci.blue", Name: "蓝结晶", Target: "enemy",
			Attack: -reduction, DurationMS: durationMS})
	}
}
