package public

import "maple/combat"

// Starred maps 1–5 stars to the client's grade 0–4. Each build gets its own
// passive; the catalog's skill tables are shared and read-only.
func Starred(def combat.Gear, newCard func(grade int) combat.Attachment) combat.Gear {
	def.MaxStars = 5
	def.New = func(b combat.GearBuild) (combat.Attachment, error) {
		grade, err := def.SpiritGrade(b.Stars)
		if err != nil {
			return nil, err
		}
		return newCard(grade), nil
	}
	return def
}
