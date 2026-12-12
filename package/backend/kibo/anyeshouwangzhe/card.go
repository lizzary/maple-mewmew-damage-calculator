package anyeshouwangzhe

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "anyeshouwangzhe.edge", Name: "锋芒毕露", Target: "self", KiboOnly: true,
			DefensePenetration: kiboDefensePenetrationPercent / 100.0})
	case "kibo":
		ctx.ConsumeMarks("dark", darkMarksConsumed)
	}
}
