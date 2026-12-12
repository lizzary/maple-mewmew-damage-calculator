package shuangrenlang

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "battleStart" {
		public.FirstFang(ctx)
	}
}
