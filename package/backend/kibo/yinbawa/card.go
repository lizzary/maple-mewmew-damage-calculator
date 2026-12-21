package yinbawa

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct {
	performer   factor.Stacks
	tier        int
	performance int
}

func newCard(skillLevel int) combat.Attachment {
	return &card{tier: skillLevel - 1}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.AddMarks("wind", 1)
	// 场上友方取施放瞬间的主控，本模型中即音霸蛙的携带者。
	stacks := c.performer.Add(ctx.Now(), performerMaxStacks, performerDurationMS)
	ctx.Buff(combat.Buff{
		Key: "yinbawa.performer", Name: "音霸蛙·演奏家", Target: "self",
		Attack: stacks * performerAttackPercent / 100, DurationMS: performerDurationMS,
	})
	// 同一只音霸蛙重新开始演奏时，以新节拍为准。
	c.performance++
	current := c.performance
	for tick := 1; tick <= songTicks; tick++ {
		// 50037001 主轨 14/74/134/194/254 帧分别注入 500370000，
		// 角色（3）和奇波（4）按各自风属性筛选，与周期治疗分开计时。
		ctx.AfterOn(combat.GlobalClock, combat.FramesMS(14+(tick-1)*60), func(ctx combat.Context) {
			if c.performance == current {
				ctx.RestoreFixedTeamEnergy("wind", energyPercent[c.tier])
				ctx.RestoreFixedTeamKiboEnergy("wind", energyPercent[c.tier])
			}
		})
		ctx.After(tick*songIntervalMS, func(ctx combat.Context) {
			if c.performance != current {
				return
			}
			ctx.Heal(combat.Heal{Name: "风暴音域", Action: combat.Kibo, Amount: ctx.KiboStats().HP * healPercent[c.tier] / 100})
			if tick == songTicks {
				ctx.Heal(combat.Heal{Name: "风暴音域·结束", Action: combat.Kibo, Amount: ctx.KiboStats().HP * finalHealPercent[c.tier] / 100})
			}
		})
	}
}
