package tufaqixiang

import (
	"math/rand"

	"maple/combat"
)

type card struct{ random *rand.Rand }

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "self", KiboOnly: true, Loadout: true, Attack: attackPercent / 100.0})
	case combat.KiboEnd:
		// 533810001 在事件 6、标签 14 时只刷新普通技能槽。
		if c.random == nil {
			c.random = combat.NewRand(ID, ctx.Slot())
		}
		if c.random.Intn(rollRange) > 0 {
			ctx.SetCooldown(combat.KiboSkill, 0)
		}
	}
}
