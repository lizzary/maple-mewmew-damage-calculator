package onslaught

import "maple/combat"

type card struct {
	grade      int
	totalMarks int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	before := c.totalMarks
	switch sig.Kind {
	case "markGain":
		c.totalMarks += sig.Count
	case "markConsume":
		c.totalMarks -= sig.Count
	default:
		return
	}
	b := combat.Buff{Key: "onslaught.overlimit", Name: "猛攻对决·超限强度", Target: "self", Overlimit: overlimitPercent[c.grade] / 100}
	switch {
	case before < 3 && c.totalMarks >= 3:
		ctx.Buff(b)
	case before >= 3 && c.totalMarks < 3:
		b.DurationMS = 8000
		ctx.Buff(b)
	}
}
