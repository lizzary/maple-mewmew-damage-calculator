package yuanqiandai

import (
	"fmt"

	"maple/combat"
)

const (
	fireKey   = "yuanqiandai.fire"
	critKey   = "yuanqiandai.crit"
	darkKey   = "yuanqiandai.dark"
	refillKey = "yuanqiandai.refill"
	thirdKey  = "yuanqiandai.third"
	quickKey  = "yuanqiandai.quick"
)

type card struct {
	tuning                       int
	levels                       map[string]int
	nextLight                    int
	fire, critStacks, darkStacks int
}

func (c *card) ratio(key string, action combat.Action) float64 {
	return skills[key][c.levels[string(action)]-1] / 100
}

func (c *card) setFire(ctx combat.Context, count int) {
	c.fire = count
	if count == 0 {
		ctx.RemoveBuff(fireKey)
		return
	}
	ctx.Buff(combat.Buff{Key: fireKey, Name: fmt.Sprintf("业火·%d层", count), Target: "self"})
}

func (c *card) gainFire(ctx combat.Context, count int) {
	c.setFire(ctx, min(6, c.fire+count))
	if c.tuning >= 1 {
		// 132 和 605 同时注入，暴击层数按授予数独立累计，满业火也会刷新。
		if !ctx.HasBuff(critKey) {
			c.critStacks = 0
		}
		c.critStacks = min(6, c.critStacks+count)
		ctx.Buff(combat.Buff{Key: critKey, Name: "下定决心", Target: "self", DurationMS: 15000, CritRate: .05 * float64(c.critStacks)})
	}
}

func (c *card) spendFire(ctx combat.Context) {
	c.setFire(ctx, c.fire-1)
	if c.tuning >= 4 {
		if !ctx.HasBuff(darkKey) {
			c.darkStacks = 0
		}
		c.darkStacks = min(6, c.darkStacks+1)
		ctx.Buff(combat.Buff{Key: darkKey, Name: "吵闹相遇", Target: "self", Element: "dark", DurationMS: 15000, ElementalDamage: .08 * float64(c.darkStacks)})
	}
	// 104001601 监听业火耗尽，602 补满、603 撤销监听。补火不重置连段。
	if c.fire == 0 && ctx.HasBuff(refillKey) {
		ctx.RemoveBuff(refillKey)
		c.gainFire(ctx, 6)
	}
}

// 104001630 / 140 / 607 只允许紧接的轻击从第三段起手。奇波不打断衔接。
func (c *card) resetCombo(ctx combat.Context, startAtThird bool) {
	c.nextLight = 0
	if startAtThird {
		ctx.Buff(combat.Buff{Key: thirdKey, Name: "乱刀·第三段起手", Target: "self", DurationMS: 5000})
	} else {
		ctx.RemoveBuff(thirdKey)
	}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 木桩不攻击，仅响应本人的完美招架反击命中。
	if sig.Kind == "perfectParry" && sig.Slot == ctx.Slot() && ctx.Active() && sig.Count > 0 {
		c.gainFire(ctx, 2)
		c.resetCombo(ctx, true)
	}
}

func quickCharge(ctx combat.Context) {
	// 104001340 无时限，104001246 在快速重击时移除。多次获得只保留一次。
	ctx.Buff(combat.Buff{Key: quickKey, Name: "乱刀·快速蓄力", Target: "self"})
}

func (c *card) ghost(ctx combat.Context, step lightStep) {
	for i := range step.ghostHits {
		// 刃心·澄明按实时共享暗印切换鬼手倍率，独立于六弦的本体翻倍。
		key := "lightGhost"
		if ctx.Marks("dark") >= 2 {
			key = "lightGhostEnhanced"
		}
		ratio := c.ratio(key, combat.Light) / float64(step.ghostHits)
		ctx.Hit(combat.Hit{Name: "鬼手·协同攻击", Ratio: ratio})
		ctx.ApplyResource("lightGhost" + step.suffix)
		// 104001628 仅挂在第五段鬼手首击，返火的暴击加成覆盖后两击。
		if step.suffix == "5" && i == 0 && c.tuning >= 2 {
			c.gainFire(ctx, 2)
		}
	}
}

func (c *card) light(ctx combat.Context) combat.Plan {
	i := c.nextLight
	if ctx.HasBuff(thirdKey) {
		i = 2
	}
	step := lightSteps[i]
	name, key := "乱刀·断界·轻击"+step.label, "light"+step.suffix
	responseFrame := 1
	if i == 0 {
		responseFrame = 0
	}
	return combat.Plan{Name: name, ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(step.frames), KiboResponseFrame: responseFrame, Apply: func(ctx combat.Context) {
		ctx.RemoveBuff(thirdKey)
		c.nextLight = (i + 1) % len(lightSteps)
		// 同一动作终点按子技能顺序处理逐击与扣层，四弦只影响扣层后的命中。
		scale := c.ratio(key, combat.Light) / skills[key][0]
		if c.tuning >= 6 && i >= 2 {
			scale *= 2
		}
		ghost := step.ghostHits > 0 && c.fire > 0
		for j, hit := range step.hits {
			if ghost && j == step.spendAt {
				c.spendFire(ctx)
			}
			ctx.Hit(combat.Hit{Name: name, Ratio: float64(hit) * scale})
			ctx.ApplyResource(key)
		}
		if ghost {
			c.ghost(ctx, step)
		}
		if step.suffix == "5" {
			quickCharge(ctx)
		}
	}}
}

func (c *card) heavy(ctx combat.Context) combat.Plan {
	// 重击输入统一按二段满蓄。
	p := combat.Plan{Name: "乱刀·断界·满蓄重击", DurationMS: combat.FramesMS(heavyFrames)}
	if ctx.HasBuff(quickKey) {
		p.Name, p.DurationMS = "乱刀·断界·快速满蓄重击", combat.FramesMS(quickHeavyFrames)
		p.During = &combat.Buff{Key: "yuanqiandai.guard", Name: "乱刀·蓄力防护", Target: "self", Poise: 1, Reduction: .8}
	}
	name := p.Name
	p.Apply = func(ctx combat.Context) {
		ctx.RemoveBuff(quickKey)
		ratio, fire := c.ratio("heavy", combat.Heavy), 3
		if c.tuning >= 2 {
			ratio *= 2
			fire++
		}
		ctx.Hit(combat.Hit{Name: name, Ratio: ratio})
		if c.tuning >= 2 {
			ctx.AddMarks("dark", 1)
		}
		c.gainFire(ctx, fire)
		c.resetCombo(ctx, c.tuning >= 2)
	}
	return p
}

// 除明确多段的轻击与鬼手外，按项目约定将整招合并为一次命中，再发放业火和暗印。
func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		return c.light(ctx), nil
	case combat.Heavy:
		return c.heavy(ctx), nil
	case combat.E:
		if ms := ctx.Cooldown("e"); ms > 0 {
			return combat.Plan{}, fmt.Errorf("百斩·一瞬冷却还剩 %d ms", ms)
		}
		return combat.Plan{Name: "百斩·一瞬", DurationMS: combat.FramesMS(eFrames), Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: "百斩·一瞬", Ratio: c.ratio("e", action)})
			c.gainFire(ctx, 3)
			ctx.AddMarks("dark", 1)
			quickCharge(ctx)
			c.resetCombo(ctx, c.tuning >= 1)
			ctx.SetCooldown("e", 10000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "拔刀·胧影", DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: "拔刀·胧影", Ratio: c.ratio("q", action)})
			c.gainFire(ctx, 4)
			ctx.AddMarks("dark", 2)
			quickCharge(ctx)
			c.resetCombo(ctx, c.tuning >= 6)
			if c.tuning >= 6 {
				ctx.Buff(combat.Buff{Key: refillKey, Name: "相伴而行·业火待补", Target: "self"})
			}
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "流刀·化影", DurationMS: combat.FramesMS(entryFrames), TimeStop: entryTimeStop, Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: "流刀·化影", Ratio: c.ratio("entry", action)})
			fire := 2
			if c.tuning >= 1 {
				fire++
			}
			c.gainFire(ctx, fire)
			ctx.SetCooldown("entry", 24000)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(ctx combat.Context) { c.resetCombo(ctx, false) }}, nil
	case combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("源千代不支持动作 %q", action)
	}
}
