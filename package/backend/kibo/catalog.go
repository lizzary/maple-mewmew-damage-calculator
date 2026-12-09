// Package kibo registers the 奇波 cards available to team builds.
package kibo

import (
	"maple/combat"
	"maple/kibo/amaerdiya"
	"maple/kibo/biyulinglong"
	"maple/kibo/dianjutang"
	"maple/kibo/fengyishijiu"
	"maple/kibo/heibaiwuan"
	"maple/kibo/jiaodouxi"
	"maple/kibo/jingjingying"
	"maple/kibo/keruixia"
	"maple/kibo/kukuerke"
	"maple/kibo/leiguanmao"
	"maple/kibo/liaoyanchilong"
	"maple/kibo/lierankuangsha"
	"maple/kibo/liuguangjinmiexingmiao"
	"maple/kibo/liyahu"
	"maple/kibo/luoxingmao"
	"maple/kibo/luoyilai"
	"maple/kibo/menghuajiuwei"
	"maple/kibo/mokongqiu"
	"maple/kibo/qieyingzhiyi"
	"maple/kibo/rongxinbulini"
	"maple/kibo/sanjiaoxi"
	"maple/kibo/sencailingdie"
	"maple/kibo/senfufu"
	"maple/kibo/sirong"
	"maple/kibo/suibingtu"
	"maple/kibo/tiezongbazhu"
	"maple/kibo/tingyushou"
	"maple/kibo/tuotuolong"
	"maple/kibo/xingyunyio"
	"maple/kibo/yanzongbazhu"
	"maple/kibo/yinbawa"
	"maple/kibo/zuanshanxi"
)

func Catalog() map[string]combat.Gear {
	definitions := []combat.Gear{
		amaerdiya.Definition,
		biyulinglong.Definition,
		dianjutang.Definition,
		fengyishijiu.Definition,
		heibaiwuan.Definition,
		jiaodouxi.Definition,
		jingjingying.Definition,
		keruixia.Definition,
		kukuerke.Definition,
		leiguanmao.Definition,
		liaoyanchilong.Definition,
		lierankuangsha.Definition,
		liuguangjinmiexingmiao.Definition,
		liyahu.Definition,
		luoxingmao.Definition,
		luoyilai.Definition,
		menghuajiuwei.Definition,
		mokongqiu.Definition,
		qieyingzhiyi.Definition,
		rongxinbulini.Definition,
		sanjiaoxi.Definition,
		sencailingdie.Definition,
		senfufu.Definition,
		sirong.Definition,
		suibingtu.Definition,
		tiezongbazhu.Definition,
		tingyushou.Definition,
		tuotuolong.Definition,
		xingyunyio.Definition,
		yanzongbazhu.Definition,
		yinbawa.Definition,
		zuanshanxi.Definition,
	}
	cards := make(map[string]combat.Gear, len(definitions))
	for _, def := range definitions {
		cards[def.ID] = def
	}
	return cards
}
