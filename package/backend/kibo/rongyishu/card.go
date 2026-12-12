package rongyishu

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "rongyishu.fur", Name: "温暖绒毛", Target: "self", KiboOnly: true,
			Action: combat.Kibo, Damage: kiboSkillDamagePercent / 100.0})
	case "kibo":
		ctx.ConsumeMarks("thunder", thunderMarksConsumed)
	}
}
