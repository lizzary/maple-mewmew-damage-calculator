package dianjutang

import "maple/combat"

type card struct {
	tier         int
	chargeStacks int
}

func newCard(level int) combat.Attachment { return &card{tier: level - 1} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "markGain" && sig.Element == "thunder" {
		// 印记由全队共享；快速充电只提高奇波自身的暴击率，同组随再触发刷新。
		const key = "dianjutang.charge"
		if !ctx.HasBuff(key) {
			c.chargeStacks = 0
		}
		c.chargeStacks = min(maxChargeStacks, c.chargeStacks+sig.Count)
		ctx.Buff(combat.Buff{Key: key, Name: "快速充电", Target: "self", KiboOnly: true,
			CritRate: float64(c.chargeStacks) * chargePercent / 100, DurationMS: chargeDurationMS})
		return
	}
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "dianjutang.conductivity", Name: "导电体", Target: "team", Unique: true, OwnerElement: "thunder",
			Element: "thunder", Damage: conductivityPercent / 100.0})
	case "kibo":
		if ctx.HasElement("thunder") {
			ctx.Buff(combat.Buff{Key: "dianjutang.overlimitCrit", Name: "雷暴旋风", Target: "self", PartnerOnly: true,
				OverlimitCritRate: combat.ScalePercent(baseOverlimitCritRatePercent, perUnit[c.tier], extraCritRateCap[c.tier], ctx.KiboBaseStats().Overlimit/100), DurationMS: durationMS})
		}
		ctx.AddMarks("thunder", 1)
	}
}
