package catalog

import (
	"maple/characters/abi"
	"maple/characters/ainisi"
	"maple/characters/falanta"
	"maple/characters/hanyouyou"
	"maple/characters/jisebeilu"
	"maple/characters/katalu"
	"maple/characters/lanxiangzi"
	"maple/characters/lily"
	"maple/characters/luluka"
	"maple/characters/maple"
	"maple/characters/midi"
	"maple/characters/misha"
	"maple/characters/moyin"
	"maple/characters/nuonuo"
	"maple/characters/pengpeng"
	"maple/characters/pepe"
	"maple/characters/ruby"
	"maple/characters/teilala"
	"maple/characters/xiaer"
	"maple/characters/xiaoyu"
	"maple/characters/xifuliya"
	"maple/characters/xinglinzhe"
	"maple/characters/yuanqiandai"
	"maple/combat"
	"maple/items"
	"maple/kibo"
	"maple/kibo/factor/flash"
	"maple/kibo/factor/initial"
	"maple/kibo/factor/regular"
	"maple/spirits"
)

func Default() combat.Registry {
	r := combat.Registry{
		Characters: map[string]combat.Character{}, Kibo: kibo.Catalog(),
		FlashFactors: flash.Catalog(), InitialFactors: initial.Catalog(), RegularFactors: regular.Catalog(),
		Items: items.Catalog(), Spirits: spirits.Catalog(),
	}
	for _, d := range []combat.Character{
		xiaoyu.Definition, maple.Definition, lily.Definition,
		pepe.Definition, lanxiangzi.Definition, ruby.Definition,
		misha.Definition, abi.Definition, luluka.Definition,
		moyin.Definition, xiaer.Definition, falanta.Definition,
		jisebeilu.Definition, hanyouyou.Definition, pengpeng.Definition,
		xifuliya.Definition, teilala.Definition, midi.Definition,
		katalu.Definition, ainisi.Definition, xinglinzhe.Definition, nuonuo.Definition,
		yuanqiandai.Definition,
	} {
		r.Characters[d.ID] = d
	}
	return r
}
