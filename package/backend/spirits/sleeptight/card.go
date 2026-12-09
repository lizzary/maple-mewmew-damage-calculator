package sleeptight

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "equip" && sig.Slot == ctx.Slot() {
		// 奇波目前只施放辅助技，专属增益保留在奇波伤害乘区。
		ctx.Buff(combat.Buff{Key: "sleeptight.kibo", Name: "安睡吧，宝贝", Target: "self", KiboOnly: true, Damage: kiboDamagePercent / 100.0})
	}
}
