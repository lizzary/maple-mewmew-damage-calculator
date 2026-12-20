package liuguangjinmiexingmiao

import (
	"fmt"
	"slices"

	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	startMS, spentPeriod int
	embers               factor.Stacks
}

func newCard(int) combat.Attachment { return &card{} }

func (c *card) starlight(now int) (period, stacks int) {
	period = (now - c.startMS) / starlightPeriodMS
	return period, min(maxStarlightStacks, period-c.spentPeriod)
}

// 星光在指令成功时清空。三条动作轨分别为 315、370、425 帧，各以一枚璀璨光弹收尾。
func (c *card) Signature(ctx combat.Context, base []combat.KiboHit) (int, []combat.KiboHit) {
	_, stacks := c.starlight(ctx.Now())
	if stacks == 0 {
		return 0, base
	}
	hits := slices.Clone(base)
	hits[0].Count += extraBoltsPerStack * stacks
	return combat.FramesMS(baseFrames + extraFramesPerStack*stacks), hits
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "battleStart":
		c.startMS = ctx.Now()
	case "kibo":
		if sig.Slot == ctx.Slot() {
			period, stacks := c.starlight(ctx.Now())
			c.spentPeriod = period
			ctx.Log(fmt.Sprintf("星光·%d枚星光弹", baseBoltCount+extraBoltsPerStack*stacks))
		}
	case "hit":
		if sig.Action == combat.Kibo && sig.Name == boltName && factor.OwnDamage(ctx, sig) {
			stacks := c.embers.Add(ctx.Now(), maxStacks, durationMS)
			ctx.Buff(combat.Buff{Key: "liuguangjinmiexingmiao.embers", Name: "烬灭", Target: "enemy",
				DefenseReduction: stacks * defenseReductionPercent / 100, DurationMS: durationMS})
		}
	}
}
