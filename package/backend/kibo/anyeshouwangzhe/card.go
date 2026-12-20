package anyeshouwangzhe

import "maple/combat"

type card struct{ tier int }

func newCard(level int) combat.Attachment { return card{tier: level - 1} }

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "anyeshouwangzhe.edge", Name: "锋芒毕露", Target: "self", KiboOnly: true,
			DefensePenetration: kiboDefensePenetrationPercent / 100.0})
	case combat.KiboEnd:
		// 三次跳劈之后，按此刻的实际缺血量及奇波攻击力计算末击基础值。
		target := ctx.TargetState()
		lost := max(0, target.MaxHP-target.HP)
		base := min(lost*lostHPDamagePercent[c.tier], ctx.KiboStats().Attack*lostHPDamageCapPercent[c.tier]) / 100
		ctx.Hit(combat.Hit{Name: sig.Name, Kibo: true, Flat: base, ToughnessRatio: finisherToughnessRatio, KiboContact: finisherContact})
		ctx.KiboBurstOnce("dark", ctx.ConsumeMarks("dark", darkMarksConsumed))
	}
}
