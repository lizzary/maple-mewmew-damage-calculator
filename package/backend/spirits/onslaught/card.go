package onslaught

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "battleStart" {
		c.check(ctx)
	}
}

// 19010701 首帧及每秒检查公式 110001，19010702 从最后一次达标起持续 8 秒。
func (c *card) check(ctx combat.Context) {
	total := 0
	for _, element := range [...]string{"fire", "thunder", "ice", "dark", "wood", "earth", "wind", "water", "light"} {
		total += ctx.Marks(element)
	}
	if total >= 3 {
		ctx.Buff(combat.Buff{Key: "onslaught.overlimit", Name: "猛攻对决·超限强度", Target: "self",
			Overlimit: overlimitPercent[c.grade] / 100, DurationMS: durationMS})
	}
	ctx.After(checkIntervalMS, c.check)
}
