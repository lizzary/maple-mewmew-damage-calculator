package feixinque

import (
	"maple/combat"
	"maple/kibo/public"
)

func newCard(int) combat.Attachment {
	// 假定搭档立即拾取医疗包，后续治疗不会转移给新主控。
	return &public.WarmHealer{Name: "医疗快递", TickMS: tickMS, Ticks: ticks, PartnerOnly: true}
}
