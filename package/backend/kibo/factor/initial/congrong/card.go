package congrong

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "battleStart" {
		// 532079001 的 timeExeFirstFrame 在首个 20 ms 战斗步触发，
		// 后续按开战起算的 20 秒周期触发，首帧不推迟周期。
		ctx.After(20, func(ctx combat.Context) { ctx.RestoreFixedKiboEnergy(energy, 0) })
		ctx.After(intervalMS, c.tick)
	}
}

func (c *card) tick(ctx combat.Context) {
	ctx.RestoreFixedKiboEnergy(energy, 0)
	ctx.After(intervalMS, c.tick)
}
