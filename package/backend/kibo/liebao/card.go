package liebao

import (
	"maple/combat"
	"maple/kibo/public"
)

func newCard(int) combat.Attachment {
	burn := public.Ignition("liebao.burn", 500216)
	return &burn
}
