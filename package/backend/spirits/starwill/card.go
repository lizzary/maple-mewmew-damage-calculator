package starwill

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 印记由队伍共享，携带者在场时也会收到后台来源的印记。
	if sig.Kind == "markGain" && sig.Count > 0 && ctx.Active() {
		ctx.RestoreEnergy(energy[c.grade])
	}
}
