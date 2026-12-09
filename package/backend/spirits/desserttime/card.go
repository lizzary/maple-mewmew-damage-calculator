package desserttime

import "maple/combat"

type card struct{ guardUntil int }

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "guard":
		// 不受击的训练木桩不能触发成功格挡。
		if sig.Slot == ctx.Slot() {
			c.guardUntil = ctx.Now() + 5000
		}
	case "markGain":
		if sig.Element == "wind" && ctx.Now() < c.guardUntil {
			ctx.Buff(combat.Buff{Key: "desserttime.attack", Name: "甜点时光", Target: "team", DurationMS: 16000, Attack: teamAttackPercent / 100.0})
		}
	}
}
