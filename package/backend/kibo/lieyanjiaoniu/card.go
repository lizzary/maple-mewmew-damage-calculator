package lieyanjiaoniu

import "maple/combat"

type card struct{ tier int }

func newCard(level int) combat.Attachment {
	return card{tier: level - 1}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "lieyanjiaoniu.horn", Name: "元素之角", Target: "self", KiboOnly: true,
			ElementalDamage: hornPercent / 100.0})
	case "kibo":
		attack := combat.ScalePercent(baseAttackPercent, extraAttackPer100AttackPercent[c.tier], extraAttackCapPercent[c.tier], ctx.KiboBaseStats().Attack/100)
		combat.BuffPair(ctx, combat.Buff{Key: "lieyanjiaoniu.attack", Name: "烈焰冲击", Attack: attack, DurationMS: durationMS})
	}
}
