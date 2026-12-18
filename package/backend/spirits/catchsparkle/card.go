package catchsparkle

import "maple/combat"

type card struct {
	grade, nextHit, recoverAt int
	inBattle                  bool
}

const key = "catchsparkle.attack"

func (c *card) grant(ctx combat.Context) {
	ctx.Buff(combat.Buff{Key: key, Name: "捕捉「闪亮」·攻击", Target: "self", Attack: attackPercent[c.grade] / 100})
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "battleStart":
		c.inBattle = true
		c.grant(ctx)
	case "damageTaken":
		// 训练木桩不主动攻击。19011203 受击时用 19011204 移除加攻并阻止恢复 2 秒。
		if !c.inBattle || sig.TargetSlot != ctx.Slot() || sig.Damage <= 0 || ctx.Now() < c.nextHit {
			return
		}
		ctx.RemoveBuff(key)
		c.nextHit = ctx.Now() + hitIntervalMS
		c.recoverAt = ctx.Now() + recoveryMS
		ctx.After(recoveryMS, func(ctx combat.Context) {
			if ctx.Now() == c.recoverAt {
				c.grant(ctx)
			}
		})
	}
}
