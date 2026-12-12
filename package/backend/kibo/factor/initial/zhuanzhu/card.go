package zhuanzhu

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "markGain" && sig.Count > 0 {
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "self", KiboOnly: true, Overlimit: overlimitPercent / 100.0, DurationMS: durationMS})
	}
}
