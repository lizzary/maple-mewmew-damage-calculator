// Package flash lists the single-slot flash factors, not any one kibo's selection.
package flash

import (
	"maple/combat"
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/chenwenzhashi"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/daodangui"
	"maple/kibo/factor/flash/diliugan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/huiyanwushuang"
	"maple/kibo/factor/flash/kuangyexinxing"
	"maple/kibo/factor/flash/leilifengxing"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/lingxiufengfan"
	"maple/kibo/factor/flash/maoxianjia"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/quanshenguanzhu"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xingyunxing"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/flash/yingnanershang"
	"maple/kibo/factor/flash/yingxiangli"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/flash/yuezhanyueyong"
	"maple/kibo/factor/flash/yuqiangzeqiang"
)

func Catalog() map[string]combat.FlashFactor {
	definitions := []combat.FlashFactor{
		maoxianjia.Definition,
		daodangui.Definition,
		yuanqimanman.Definition,
		yingnanershang.Definition,
		yingxiangli.Definition,
		huiyanwushuang.Definition,
		diliugan.Definition,
		lingxiufengfan.Definition,
		gancuililuo.Definition,
		tufaqixiang.Definition,
		yuqiangzeqiang.Definition,
		kuangyexinxing.Definition,
		xingyunxing.Definition,
		chenwenzhashi.Definition,
		wukongburu.Definition,
		leilifengxing.Definition,
		lingqiaoconghui.Definition,
		dalishi.Definition,
		quanshenguanzhu.Definition,
		yuezhanyueyong.Definition,
		quanneng.Definition,
		xinjirufen.Definition,
		xingyun.Definition,
		chaofan.Definition,
	}
	cards := make(map[string]combat.FlashFactor, len(definitions))
	for _, def := range definitions {
		cards[def.ID] = def
	}
	return cards
}
