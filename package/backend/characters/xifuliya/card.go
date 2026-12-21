package xifuliya

import (
	"fmt"

	"maple/combat"
)

const entryArrows = 5

type card struct {
	tuning, critStacks      int
	levels                  map[string]int
	stage, whispers, blooms int
	lumiGeneration          int
}

func (c *card) ratio(table string, action combat.Action) float64 {
	return skills[table][max(1, c.levels[string(action)])-1] / 100
}

// 露米随西芙莉雅在场。资料只有每轮射击的倍率，暂按每两秒一次，重新入场从头计时。
func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "movingShot" && sig.Slot == ctx.Slot() && sig.Action == combat.Light && !sig.Kibo && sig.Count > 0 && ctx.Active() {
		for range sig.Count {
			ctx.ApplyResource("movingShot")
		}
		if c.tuning >= 2 {
			c.whisper(ctx, sig.Count)
		}
	}
	if sig.Kind != "equip" && sig.Kind != "switch" {
		return
	}
	c.lumiGeneration++
	if ctx.Active() {
		c.scheduleLumi(ctx, c.lumiGeneration)
	}
}

func (c *card) whisper(ctx combat.Context, hits int) {
	if ctx.HasBuff(windBreathKey) {
		return
	}
	c.whispers += hits
	if c.whispers < 10 {
		return
	}
	c.whispers, c.blooms = 0, 0
	breath := combat.Buff{Key: windBreathKey, Name: "风息", Target: "self", DurationMS: 15000, OverlimitDamage: .18}
	if c.tuning >= 2 {
		breath.OverlimitFlat = 150
	}
	ctx.Buff(breath)
	ctx.AddMarks("wind", 1)
}

func (c *card) scheduleLumi(ctx combat.Context, generation int) {
	ctx.After(2000, func(ctx combat.Context) {
		if generation != c.lumiGeneration {
			return
		}
		ctx.Hit(combat.Hit{Name: "露米·自动射击", Ratio: c.ratio("lumiLight", combat.Light)})
		ctx.ApplyResource("lumiLight")
		c.scheduleLumi(ctx, generation)
	})
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		stage := c.stage % 3
		name := fmt.Sprintf("疾风之箭·轻击%d", stage+1)
		return combat.Plan{Name: name, ResourceKey: fmt.Sprintf("light%d", stage+1), DurationMS: combat.FramesMS(lightFrames[stage]), KiboRepeatFrame: [...]int{0, 4, 0}[stage], Apply: func(ctx combat.Context) {
			c.stage = stage + 1
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio("light", action) * lightPortions[stage] / 111})
			c.whisper(ctx, lightArrows[stage])
		}}, nil
	case combat.Heavy:
		return combat.Plan{Name: "疾风之箭·重击", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(heavyFrames), Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "疾风之箭·重击", Ratio: c.ratio("heavy", action)})
			ctx.ApplyResource("heavy")
			if c.tuning >= 6 {
				if !ctx.HasBuff("xifuliya.crit") {
					c.critStacks = 0
				}
				// 仅本体两次接触，露米、绽放与超限不再叠层。
				c.critStacks = min(4, c.critStacks+2)
				ctx.Buff(combat.Buff{Key: "xifuliya.crit", Name: "风语低唱", Target: "self", DurationMS: 20000, OverlimitCritRate: .05 * float64(c.critStacks)})
			}
			if ctx.HasBuff(windBreathKey) {
				// 一次重击有两次 24% 风伤接触，每次各叠一层绽放。
				c.blooms += 2
				if c.blooms >= 4 {
					c.blooms = 0
					ctx.Hit(combat.Hit{Name: "绽放", Element: "wood", Ratio: c.ratio("bloom", action)})
					ctx.ApplyResource("bloom")
					for _, element := range []string{"wind", "wood"} {
						if ctx.ConsumeMarks(element, 1) > 0 {
							ctx.Burst(element, 1)
							break
						}
					}
				}
			}
			ctx.Hit(combat.Hit{Name: "露米·重击协同", Ratio: c.ratio("lumiHeavy", action)})
			ctx.ApplyResource("lumiHeavy")
		}}, nil
	case combat.E:
		if left := ctx.Cooldown("e"); left > 0 {
			return combat.Plan{}, fmt.Errorf("穿流之舞冷却还剩 %d ms", left)
		}
		// 滑铲第 3 帧切至 10700142，该轨第 8 帧广播搭档指令。
		return combat.Plan{Name: "穿流之舞", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(eFrames), KiboResponseFrame: 3 + 8, Apply: func(ctx combat.Context) {
			c.stage = 0
			// 木段四次等倍率命中；第一击消耗木印记后，盛放可提升后续命中的超限强度。
			wood := c.ratio("e", action)
			ctx.Hit(combat.Hit{Name: "穿流之舞·木首击", Element: "wood", Ratio: wood / 4})
			ctx.ApplyResource("eWood")
			ctx.Burst("wood", ctx.ConsumeMarks("wood", 1))
			ctx.Hit(combat.Hit{Name: "穿流之舞·木后续", Element: "wood", Ratio: wood * 3 / 4})
			for range 3 {
				ctx.ApplyResource("eWood")
			}
			ctx.Hit(combat.Hit{Name: "穿流之舞·风", Ratio: c.ratio("eWind", action)})
			ctx.ApplyResource("eWind")
			if c.tuning >= 1 {
				ctx.AddMarks("wind", 1)
			}
			ctx.Hit(combat.Hit{Name: "露米·星鸣协同", Ratio: c.ratio("lumiE", action)})
			ctx.ApplyResource("lumiE")
			ctx.SetCooldown("e", 18000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "烈风回旋曲", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "烈风回旋曲", Ratio: c.ratio("q", action)})
			ctx.ApplyResource("q")
			wind := ctx.ConsumeMarks("wind", 2)
			ctx.BurstOnce("wind", wind)
			if c.tuning >= 4 && wind > 0 {
				// 首击的额外范围效果（10700162）先于末击原有的木超限。
				ctx.AddMarks("wood", 1)
				ctx.Burst("wood", ctx.ConsumeMarks("wood", 1))
			}
			ctx.BurstOnce("wood", ctx.ConsumeMarks("wood", 2))
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "余音之痕", DurationMS: combat.FramesMS(entryFrames), TimeStop: entryTimeStop, Apply: func(ctx combat.Context) {
			// 10700121 的 209/210 均为单箭倍率。沿用固定目标全中，合并为一次伤害。
			ctx.Hit(combat.Hit{Name: "余音之痕", Ratio: entryArrows * (c.ratio("entry", action) + c.ratio("entryGround", action))})
			ctx.AddMarks("wood", 1)
			ctx.SetCooldown("entry", 24000)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(combat.Context) { c.stage = 0 }}, nil
	case combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("西芙莉雅不支持动作 %q", action)
	}
}
