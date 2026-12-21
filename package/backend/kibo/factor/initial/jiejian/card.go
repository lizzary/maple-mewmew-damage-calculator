package jiejian

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.TrackKiboSkillEnds(c)
	case combat.KiboSkill:
		// 532070001 监听事件 6 且要求标签 13，532070002 不可增幅。
		ctx.RestoreFixedKiboEnergy(0, maxEnergyPercent/100.0)
	}
}
