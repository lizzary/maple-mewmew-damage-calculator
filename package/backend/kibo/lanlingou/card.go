package lanlingou

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		combat.BuffPair(ctx, combat.Buff{Key: "lanlingou.energyBody", Name: "能量体", EnergyRecharge: energyBodyPercent / 100.0})
	case "kibo":
		ctx.AddMarks("wind", 1)
	}
}
