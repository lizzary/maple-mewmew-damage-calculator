package lanjingci

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct{ tier int }

func newCard(level int) combat.Attachment {
	return &card{tier: level - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "kibo", combat.KiboSkill:
		// 510130402 与炎晶甲共用，向全体角色和奇波注入同一组层数。
		ctx.Buff(combat.Buff{Key: "kibo.crystal", Name: "蓄能结晶", Target: "team", Unique: true,
			MaxStacks: maxStacks, Overlimit: overlimitPerStackPercent / 100.0, DurationMS: crystalDurationMS})
	case "hit":
		// 旋转和爆发不附加蓝结晶。同一时刻命中的冰刺只需刷新一次。
		if sig.Action != combat.Kibo || sig.KiboContact != firstSpikeContact || !factor.OwnDamage(ctx, sig) {
			return
		}
		reduction := combat.ScalePercent(baseAttackReductionPercent, extraAttackReductionPer100AttackPercent[c.tier], extraAttackReductionCapPercent[c.tier], ctx.KiboBaseStats().Attack/100)
		ctx.Buff(combat.Buff{Key: "lanjingci.blue", Name: "蓝结晶", Target: "enemy", Unique: true,
			Attack: -reduction, DurationMS: durationMS})
	}
}
