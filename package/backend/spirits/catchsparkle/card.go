package catchsparkle

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// The training dummy never attacks; there is no incoming damage during a rotation.
	if sig.Kind == "equip" {
		ctx.Buff(combat.Buff{Key: "catchsparkle.attack", Name: "捕捉「闪亮」·攻击", Target: "self", Attack: attackPercent[c.grade] / 100})
	}
}
