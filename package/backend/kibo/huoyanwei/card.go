package huoyanwei

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "huoyanwei.armor", Name: "岩甲", Target: "self", KiboOnly: true, Defense: kiboDefensePercent / 100.0})
	case "kibo":
		// 爆岩护盾是独立的反击召唤物 480156，并非授予角色的护盾。
		ctx.AddMarks("fire", fireMarks)
	}
}
