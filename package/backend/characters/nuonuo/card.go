package nuonuo

import (
	"fmt"
	"maple/combat"
)

type card struct {
	tuning          int
	levels          map[string]int
	stage           int
	chargedFollowup bool
	goldStacks      int
}

func (c *card) ratio(table string, action combat.Action) float64 {
	return skills[table][max(1, c.levels[string(action)])-1] / 100
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if c.tuning < 6 || sig.Kind != "hit" || sig.Slot != ctx.Slot() || !sig.Overlimit || sig.Kibo {
		return
	}
	if !ctx.HasBuff("nuonuo.gold") {
		c.goldStacks = 0
	}
	c.goldStacks = min(3, c.goldStacks+1)
	ctx.Buff(combat.Buff{Key: "nuonuo.gold", Name: "金灿灿", Target: "team", Attack: .05 * float64(c.goldStacks), DurationMS: 24000})
}

func (c *card) heavy(frames int) combat.Plan {
	// 两种输入均按三段满蓄结算，技能后轻击派生省去蓄力。
	p := combat.Plan{Name: "咻咻嘿咻·三段蓄力", Action: combat.Heavy, ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(frames)}
	p.During = &combat.Buff{Key: "nuonuo.guard", Name: "咻咻嘿咻·蓄力", Target: "self", Poise: 1}
	if c.tuning >= 1 {
		p.During.Name, p.During.Reduction = "硬邦邦", .20
	}
	p.Apply = func(ctx combat.Context) {
		c.stage, c.chargedFollowup = 0, false
		ratio := c.ratio("heavy", combat.Heavy)
		if c.tuning >= 1 {
			ratio *= 1.20
		}
		if c.tuning >= 4 {
			// 199003407/413 在攻击轨道第 0 帧生效，增伤包含本次满蓄。
			if left := ctx.Cooldown("e"); left > 0 {
				combat.SetRemainingSkillCooldown(ctx, max(0, left-1000))
			}
			ctx.Buff(combat.Buff{Key: "nuonuo.shine", Name: "亮晶晶", Target: "self", HeavyDamage: .15, DurationMS: 15000})
		}
		ctx.Hit(combat.Hit{Name: p.Name, Ratio: ratio})
		// 199003148 在消印前命中。第二击 150 成功时先注入 152 再触发 699，
		// 后三次 213 才能使用本次地超限的受削韧加成。
		ctx.ApplyResource("heavyHit")
		if ctx.ConsumeMarks("earth", 1) > 0 {
			ctx.ApplyResource("heavyBreak")
			ctx.BurstOnce("earth", 1)
			ctx.Pursuit(1)
		} else {
			ctx.ApplyResource("heavyHit")
		}
		ctx.ApplyResource("heavyTail")
		ctx.Buff(combat.Buff{Key: "nuonuo.hammer", Name: "铛铛铛", Target: "team", Attack: .15, DurationMS: 24000})
	}
	return p
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		if c.chargedFollowup {
			return c.heavy(heavyFrames), nil
		}
		stage := c.stage%5 + 1
		key := fmt.Sprintf("light%d", stage)
		name := fmt.Sprintf("咻咻嘿咻·轻击%d", stage)
		responseFrame := [...]int{1, 14, 1, 1, 1}[stage-1]
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: combat.FramesMS(lightFrames[stage-1]), KiboResponseFrame: responseFrame, Apply: func(ctx combat.Context) {
			c.stage = stage
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, action)})
		}}, nil
	case combat.Heavy:
		return c.heavy(chargeFrames + heavyFrames), nil
	case combat.E:
		if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("轰隆隆锤冷却还剩 %d ms", left)
		}
		return combat.Plan{Name: "轰隆隆锤", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(eFrames), KiboResponseFrame: 32, Apply: func(ctx combat.Context) {
			// 派生窗口无公开秒数，按紧接技能的下一次普攻处理。奇波瞬发保留派生。
			c.stage, c.chargedFollowup = 0, true
			ctx.Hit(combat.Hit{Name: "轰隆隆锤", Ratio: c.ratio("e", action)})
			// 17198304346320001 第 34 帧先 020 后 650，余下四击享受该地印。
			ctx.ApplyResource("eFirst")
			ctx.AddMarks("earth", 1)
			ctx.ApplyResource("eTail")
			ctx.SetCooldown("e", 16000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "呼拉拉猛锤", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			c.stage, c.chargedFollowup = 0, true
			ctx.Hit(combat.Hit{Name: "呼拉拉猛锤", Ratio: c.ratio("q", action)})
			// 17198304347810001 第 94 帧：239 检查地印并挂 240→245，241 实扣。
			// 107202 取地印(650)消耗数 × 2000 万分点，叠加到 222，仅限标签 303。
			if n := ctx.ConsumeMarks("earth", 3); n > 0 {
				ctx.Buff(combat.Buff{Key: "nuonuo.qBreak", Name: "呼拉拉猛锤·架势破坏效率", Target: "self",
					Action: combat.Q, DurationMS: 2000, BreakEfficiency: .20 * float64(n)})
				// 241 成功分支先注入 699 再注入首击 424，多枚印记合并为一次超限。
				ctx.BurstOnce("earth", n)
				ctx.Pursuit(n)
				ctx.ApplyResource("qBreak")
			} else {
				ctx.ApplyResource("q")
			}
			ctx.ApplyResource("qTail")
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "嘭咚锤", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(entryFrames), TimeStop: entryTimeStop, Apply: func(ctx combat.Context) {
			// 17333946948360000：404 在第 0、30 帧各加一印，210 第 33 帧命中。
			if c.tuning >= 2 {
				ctx.AddMarks("earth", 2)
			}
			ctx.Hit(combat.Hit{Name: "嘭咚锤", Ratio: c.ratio("entry", action)})
			ctx.ApplyResource("entryFirst")
			if c.tuning >= 2 {
				// 411→412 在第 87 帧才生效，覆盖 88、93、98、103 帧的四击。
				ctx.Buff(combat.Buff{Key: "nuonuo.weight", Name: "沉甸甸", Target: "self", BreakEfficiency: .20, DurationMS: 15000})
			}
			ctx.ApplyResource("entryTail")
			ctx.SetCooldown("entry", 24000)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(combat.Context) { c.stage, c.chargedFollowup = 0, false }}, nil
	case combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("诺诺不支持动作 %q", action)
	}
}
