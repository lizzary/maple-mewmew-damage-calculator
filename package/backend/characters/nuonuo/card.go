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

func (c *card) heavy() combat.Plan {
	// 没有蓄力档输入，重击统一蓄满。技能派生走同一重击倍率、削韧分支和时长。
	p := combat.Plan{Name: "咻咻嘿咻·三段蓄力", Action: combat.Heavy, ResourceKey: "heavy", DurationMS: 1000}
	if c.tuning >= 1 {
		p.During = &combat.Buff{Key: "nuonuo.guard", Name: "硬邦邦", Target: "self", Reduction: .20}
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
		if n := ctx.ConsumeMarks("earth", 1); n > 0 {
			ctx.BurstOnce("earth", n)
			ctx.Pursuit(n)
			ctx.ApplyResource("heavyBreak")
		}
		ctx.Buff(combat.Buff{Key: "nuonuo.hammer", Name: "铛铛铛", Target: "team", Attack: .15, DurationMS: 24000})
	}
	return p
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		if c.chargedFollowup {
			return c.heavy(), nil
		}
		stage := c.stage%5 + 1
		key := fmt.Sprintf("light%d", stage)
		name := fmt.Sprintf("咻咻嘿咻·轻击%d", stage)
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: 500, Apply: func(ctx combat.Context) {
			c.stage = stage
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, action)})
		}}, nil
	case combat.Heavy:
		return c.heavy(), nil
	case combat.E:
		if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("轰隆隆锤冷却还剩 %d ms", left)
		}
		return combat.Plan{Name: "轰隆隆锤", DurationMS: 1000, Apply: func(ctx combat.Context) {
			// 派生窗口无公开秒数，按紧接技能的下一次普攻处理。奇波瞬发保留派生。
			c.stage, c.chargedFollowup = 0, true
			ctx.Hit(combat.Hit{Name: "轰隆隆锤", Ratio: c.ratio("e", action)})
			ctx.AddMarks("earth", 1)
			ctx.SetCooldown("e", 16000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "呼拉拉猛锤", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage, c.chargedFollowup = 0, true
			ctx.Hit(combat.Hit{Name: "呼拉拉猛锤", Ratio: c.ratio("q", action)})
			n := ctx.ConsumeMarks("earth", 3)
			if n > 0 {
				ctx.BurstOnce("earth", n)
				ctx.Pursuit(n)
				ctx.ApplyResource("qBreak")
			}
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "嘭咚锤", DurationMS: 1000, Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: "嘭咚锤", Ratio: c.ratio("entry", action)})
			if c.tuning >= 2 {
				ctx.AddMarks("earth", 2)
				ctx.Buff(combat.Buff{Key: "nuonuo.weight", Name: "沉甸甸", Target: "self", BreakEfficiency: .20, DurationMS: 15000})
			}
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
