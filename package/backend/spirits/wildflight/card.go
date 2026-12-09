package wildflight

import "maple/combat"

type card struct{}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "markGain" || !ctx.Active() || sig.Element != "fire" {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "wildflight.overlimit", Name: "失控飞行", Target: "team", DurationMS: 24000,
		Overlimit: overlimitPercent / 100.0,
	})
}
