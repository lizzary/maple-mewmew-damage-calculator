package panjiashou

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		defense := ctx.KiboBaseStats().Defense
		ctx.Buff(combat.Buff{Key: "panjiashou.armor", Name: "磐岩护甲", Target: "team", Unique: true, OwnerElement: "earth",
			AttackFlat: defense * attackPerBaseDefensePercent / 100})
	case "kibo":
		ctx.Buff(combat.Buff{Key: "panjiashou.charge", Name: "护甲冲锋", Target: "self", KiboOnly: true,
			BreakEfficiency: kiboBreakEfficiencyPercent / 100.0, DurationMS: durationMS})
	case "hit":
		if sig.Kibo && sig.Action == combat.Kibo && sig.KiboContact == 1 {
			ctx.AddMarks("earth", earthMarks)
		}
	}
}
