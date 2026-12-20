package yanzhuojiaoyang

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "yanzhuojiaoyang.horn", Name: "元素之角", Target: "self", KiboOnly: true,
			ElementalDamage: hornPercent / 100.0})
	case "hit":
		// 第二次踩踏命中后才检查火印，成功时先提高超限强度，再触发烈焰。
		if sig.Action != combat.Kibo || sig.KiboContact != 2 || ctx.ConsumeMarks("fire", fireMarksConsumed) == 0 {
			return
		}
		ctx.Buff(combat.Buff{Key: "yanzhuojiaoyang.overlimit", Name: "爆炎踏击", Target: "self", KiboOnly: true,
			Overlimit: kiboOverlimitPercent / 100.0, DurationMS: durationMS})
		ctx.KiboBurstOnce("fire", fireMarksConsumed)
	}
}
