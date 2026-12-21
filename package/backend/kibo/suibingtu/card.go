package suibingtu

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "suibingtu.affinity", Name: "元素亲和", Target: "self", KiboOnly: true,
			ElementalDamage: affinityPercent / 100.0, Reduction: affinityPercent / 100.0})
	case "battleStart", "enterField":
		ctx.Buff(combat.Buff{Key: "suibingtu.entry", Name: "机灵可爱", Target: "self", KiboOnly: true,
			Attack: entryPercent / 100.0, BreakEfficiency: entryPercent / 100.0, DurationMS: durationMS})
	case "kibo":
		ctx.Buff(combat.Buff{Key: "suibingtu.break", Name: "架势破坏效率提高·大", Target: "team", Unique: true, OwnerElement: "ice",
			BreakEfficiency: breakEfficiencyPercent / 100.0, DurationMS: durationMS})
		ctx.AddMarks("ice", 1)
	}
}
