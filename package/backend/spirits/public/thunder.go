package public

import "maple/combat"

// WatchThunderMarks 对应 19004001、19004600 的定时触发器。首帧和每秒
// 按公式 1007 检查雷印记 (250) > 1，命中条件后刷新 1100 毫秒的子效果。
func WatchThunderMarks(ctx combat.Context, trigger func(combat.Context, int)) {
	if ctx.Marks("thunder") >= 2 {
		trigger(ctx, 1100)
	}
	ctx.After(1000, func(ctx combat.Context) { WatchThunderMarks(ctx, trigger) })
}
