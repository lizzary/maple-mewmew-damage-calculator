package manlingou

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		combat.BuffPair(ctx, combat.Buff{Key: "manlingou.energyBody", Name: "能量体", EnergyRecharge: energyBodyPercent / 100.0})
	case "hit":
		if sig.Action != combat.Kibo || sig.KiboContact != 1 || sig.Damage <= 0 {
			return
		}
		if ctx.ConsumeMarks("wood", woodMarksConsumed) > 0 {
			ctx.Buff(combat.Buff{Key: "manlingou.bind", Name: "束缚", Target: "enemy", Unique: true, DurationMS: bindDurationMS})
		}
	}
}
