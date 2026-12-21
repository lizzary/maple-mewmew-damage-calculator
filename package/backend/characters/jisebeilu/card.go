package jisebeilu

import (
	"fmt"
	"maple/combat"
)

type card struct {
	tuning, serviceStacks, breakStacks int
	levels                             map[string]int
	lightStage, nextHeavy              int
	breakDeadline                      int
}

func (c *card) ratio(table string, action combat.Action) float64 {
	return skills[table][max(1, c.levels[string(action)])-1] / 100
}

// 每次只选一种属性。优先消耗能提供更多印记的一种，同数时依技能文案顺序取雷。
func marks(ctx combat.Context, limit int) (string, int) {
	thunder, dark := min(limit, ctx.Marks("thunder")), min(limit, ctx.Marks("dark"))
	if dark > thunder {
		return "dark", dark
	}
	return "thunder", thunder
}

func react(ctx combat.Context, key string, limit int) {
	element, n := marks(ctx, limit)
	// 112001305 二型为 282→304，三型 268 和星决 260 则先注入替换伤害，
	// 再注入四弦 282。逐击引爆，下一击按届时生效的受削韧层数计算。
	for i := 0; i < limit; i++ {
		if i >= n || ctx.ConsumeMarks(element, 1) == 0 {
			ctx.ApplyResource(key)
			continue
		}
		if key == "heavy2" {
			ctx.BurstOnce(element, 1)
			ctx.ApplyResource(key + "Break")
		} else {
			ctx.ApplyResource(key + "Break")
			ctx.BurstOnce(element, 1)
		}
		ctx.Pursuit(1)
	}
}

// 一次符合条件的动作只加一层，不按多段命中或消耗印记的数量重复触发。
func (c *card) service(ctx combat.Context) {
	if c.tuning < 2 {
		return
	}
	if !ctx.HasBuff("jisebeilu.service") {
		c.serviceStacks = 0
	}
	c.serviceStacks = min(3, c.serviceStacks+1)
	n := float64(c.serviceStacks)
	ctx.Buff(combat.Buff{Key: "jisebeilu.service", Name: "有什么可以帮您？", Target: "self", Element: "thunder", ElementalDamage: .09 * n, DurationMS: 15000})
	ctx.Buff(combat.Buff{Key: "jisebeilu.guard", Name: "有什么可以帮您？·减伤", Target: "self", Reduction: .25 * n, DurationMS: 15000})
}

func (c *card) OnEvent(ctx combat.Context, s combat.Signal) {
	if s.Kind == combat.ToughnessBreak && c.breakDeadline > ctx.Now() {
		ctx.Buff(combat.Buff{Key: "jisebeilu.breakAttack", Name: "女仆的逐客令·破势", Target: "team", DurationMS: 15000, Attack: c.ratio("breakAttack", combat.Q)})
		c.breakDeadline = 0
	}
	if s.Slot != ctx.Slot() || s.Kibo {
		return
	}
	if c.tuning >= 4 && s.Kind == "hit" && s.Overlimit {
		if !ctx.HasBuff("jisebeilu.cleanup") {
			c.breakStacks = 0
		}
		c.breakStacks = min(3, c.breakStacks+1)
		ctx.Buff(combat.Buff{Key: "jisebeilu.cleanup", Name: "我会负责善后", Target: "enemy", BreakTaken: .06 * float64(c.breakStacks), DurationMS: 24000})
	}
	if c.tuning >= 6 && s.Kind == "markConsume" && s.Action == combat.Q && s.Count > 0 {
		ctx.Buff(combat.Buff{Key: "jisebeilu.dinner", Name: "请·用·餐", Target: "team", CritRate: .08, CritDamage: .16, DurationMS: 24000})
	}
}

func (c *card) Plan(ctx combat.Context, a combat.Action) (combat.Plan, error) {
	switch a {
	case combat.Light:
		stage := c.lightStage%5 + 1
		key := fmt.Sprintf("light%d", stage)
		name := fmt.Sprintf("女仆的清扫·轻击%d", stage)
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: combat.FramesMS(lightFrames[stage-1]), Apply: func(ctx combat.Context) {
			c.lightStage, c.nextHeavy = stage, 0
			if stage >= 2 {
				c.nextHeavy = 2
				if stage >= 4 {
					c.nextHeavy = 3
				}
			}
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, a)})
		}}, nil
	case combat.Heavy:
		// 两型蓄力重击按满蓄力。E、入场或对应普攻段可衔接二型，Q、普攻四五段可衔接三型。
		key, name, limit := "heavy", "女仆的清扫·重击", 0
		frames := heavyFrames
		switch c.nextHeavy {
		case 2:
			key, name, limit = "heavy2", "女仆的清扫·重击第二型", 1
			frames = heavy2Frames
		case 3:
			key, name, limit = "heavy3", "女仆的清扫·重击第三型", 2
			frames = heavy3Frames
		}
		var charge *combat.Buff
		if limit > 0 {
			charge = &combat.Buff{Key: "jisebeilu.charge", Name: name, Target: "self", Poise: 1}
		}
		return combat.Plan{Name: name, ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(frames), During: charge, Apply: func(ctx combat.Context) {
			c.lightStage, c.nextHeavy = 0, 0
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, a)})
			if limit == 0 {
				ctx.ApplyResource(key)
				return
			}
			if key == "heavy3" {
				ctx.ApplyResource("heavy3Charge")
			}
			c.service(ctx)
			// 二型 17420074250750000 的第 45 帧先加怪力再判定第三击，
			// 三型 17479113592920000 的第 32 帧在第二击后加怪力。
			// 两者在 112001287→256（属性 222，无标签限制）以前各有两次释放命中。
			ctx.ApplyResource(key)
			ctx.ApplyResource(key)
			ctx.Buff(combat.Buff{Key: "jisebeilu.might", Name: "怪力", Target: "team", DurationMS: 12000, BreakEfficiency: .30})
			react(ctx, key, limit)
			if key == "heavy2" {
				ctx.ApplyResource(key)
				ctx.ApplyResource(key)
			}
			combat.SetRemainingSkillCooldown(ctx, max(0, ctx.Cooldown("e")-3000))
		}}, nil
	case combat.E:
		if ms := ctx.Cooldown("e"); ms > 0 {
			return combat.Plan{}, fmt.Errorf("女仆的问候礼冷却还剩 %d ms", ms)
		}
		return combat.Plan{Name: "女仆的问候礼", DurationMS: combat.FramesMS(eFrames), KiboResponseFrame: 11, Apply: func(ctx combat.Context) {
			c.lightStage, c.nextHeavy = 0, 2
			if c.tuning >= 1 {
				c.nextHeavy = 3 // 112001281 将 E 后的重击输入从分轨 10 切至 11。
			}
			ctx.Hit(combat.Hit{Name: "女仆的问候礼", Ratio: c.ratio("e", a)})
			c.service(ctx)
			ctx.AddMarks("thunder", 1)
			ctx.AddMarks("dark", 1)
			ctx.SetCooldown("e", 16000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "女仆的逐客令", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			c.lightStage, c.nextHeavy = 0, 3
			c.breakDeadline = ctx.Now() + 12000
			ctx.Hit(combat.Hit{Name: "女仆的逐客令", Ratio: c.ratio("q", a)})
			// 17420073802310000 第 234、240 帧（第 4、5 击）分别判定消印。
			ctx.ApplyResource("qTriple")
			react(ctx, "q", 2)
			ctx.ApplyResource("qTriple")
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "女仆的心得", DurationMS: combat.FramesMS(entryFrames), Apply: func(ctx combat.Context) {
			c.lightStage, c.nextHeavy = 0, 2
			// 17492803313660000 的 279 在第 0 帧，先于第 7 帧的入场首击。
			if c.tuning >= 1 {
				ctx.Buff(combat.Buff{Key: "jisebeilu.greeting", Name: "向您致以问候", Target: "self", BreakEfficiency: .20, DurationMS: 15000})
			}
			ctx.Hit(combat.Hit{Name: "女仆的心得", Ratio: c.ratio("entry", a)})
			c.service(ctx)
			ctx.SetCooldown("entry", 24000)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(combat.Context) { c.lightStage, c.nextHeavy = 0, 0 }}, nil
	case combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("姬瑟贝露不支持动作 %q", a)
	}
}
