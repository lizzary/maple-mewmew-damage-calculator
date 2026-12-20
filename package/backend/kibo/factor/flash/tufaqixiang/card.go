package tufaqixiang

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "self", KiboOnly: true, Loadout: true, Attack: attackPercent / 100.0})
	case "kibo":
		// The guaranteed reset is for ordinary skills, not the signature that triggered it.
		ctx.SetCooldown(combat.KiboSkill, 0)
	}
}
