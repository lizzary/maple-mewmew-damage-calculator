package public

// Quality is an equipment craftsmanship tier and its main-attribute factor.
type Quality struct {
	Name   string  `json:"name"`
	Factor float64 `json:"factor"`
}

// Qualities lists the craftsmanship tiers from lowest to highest.
func Qualities() []Quality {
	names := []string{"新手", "进阶", "精良", "史诗", "传奇"}
	tiers := make([]Quality, len(names))
	for i, name := range names {
		tiers[i] = Quality{name, QualityFactor(name)}
	}
	return tiers
}

// AffixCurves exposes each affix's values by combined level (index 0 is level 1).
// Each row holds the two columns of the affix description in order.
func AffixCurves() map[string][][2]float64 {
	curves := make(map[string][][2]float64, len(affixCurves))
	for name, curve := range affixCurves {
		rows := make([][2]float64, len(curve))
		for i, v := range curve {
			rows[i] = [2]float64{v.first, v.second}
		}
		curves[name] = rows
	}
	return curves
}
