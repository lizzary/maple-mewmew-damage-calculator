package dulutraining

import "maple/combat"

type card struct {
	grade   int
	readyAt int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19011501 与「一点都不痛」同为治疗触发器 44。延时治疗从首跳计时，
	// 多名受疗者共用间隔。奇波治疗和无角色动作的附件治疗不触发。
	if sig.Kind != "heal" || sig.Slot != ctx.Slot() || sig.Kibo || sig.Action == "" || ctx.Now() < c.readyAt {
		return
	}
	c.readyAt = ctx.Now() + 6000
	ctx.RestoreEnergy(energy[c.grade])
}
