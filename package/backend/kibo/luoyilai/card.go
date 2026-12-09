package luoyilai

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		// 多段光束按命中木桩并叠满神圣惩戒处理；只结算团队可用的光易伤。
		ctx.Buff(combat.Buff{Key: "luoyilai.judgment", Name: "神圣惩戒", Target: "enemy", Element: "light",
			Vulnerability: vulnerabilityPerHitPercent * maxStacks / 100.0, DurationMS: durationMS})
	}
}
