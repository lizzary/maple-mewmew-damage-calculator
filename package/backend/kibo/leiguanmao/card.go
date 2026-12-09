package leiguanmao

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 雷冠之力只有奇波伤害，施放事件由时间轴记录。
	if sig.Kind == "equip" && sig.Slot == ctx.Slot() {
		ctx.Buff(combat.Buff{Key: "leiguanmao.horn", Name: "元素之角", Target: "self", KiboOnly: true, ElementalDamage: elementalPercent / 100.0})
	}
}
