// Package initial registers one highest-rarity variant per innate factor.
package initial

import (
	"maple/combat"
	"maple/kibo/factor/initial/binghuojiaorong"
	"maple/kibo/factor/initial/boai"
	"maple/kibo/factor/initial/buhuabing"
	"maple/kibo/factor/initial/buqubunao"
	"maple/kibo/factor/initial/chaodaoti"
	"maple/kibo/factor/initial/chengcherushui"
	"maple/kibo/factor/initial/chiyang"
	"maple/kibo/factor/initial/congrong"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/fenfa"
	"maple/kibo/factor/initial/fengsuirenxin"
	"maple/kibo/factor/initial/guanghui"
	"maple/kibo/factor/initial/guore"
	"maple/kibo/factor/initial/haoyunchangzai"
	"maple/kibo/factor/initial/jianren"
	"maple/kibo/factor/initial/jiaoxiarufeng"
	"maple/kibo/factor/initial/jiejian"
	"maple/kibo/factor/initial/jufenghuashen"
	"maple/kibo/factor/initial/kailang"
	"maple/kibo/factor/initial/kaixinguo"
	"maple/kibo/factor/initial/laladui"
	"maple/kibo/factor/initial/leibaoshizhe"
	"maple/kibo/factor/initial/leiyujiaojia"
	"maple/kibo/factor/initial/lianxue"
	"maple/kibo/factor/initial/liluo"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/factor/initial/lixing"
	"maple/kibo/factor/initial/mengmengtianxin"
	"maple/kibo/factor/initial/mianmianjudao"
	"maple/kibo/factor/initial/naixin"
	"maple/kibo/factor/initial/qinjinziran"
	"maple/kibo/factor/initial/ruibukedang"
	"maple/kibo/factor/initial/sijierdong"
	"maple/kibo/factor/initial/wanqiangdouzhi"
	"maple/kibo/factor/initial/weiguang"
	"maple/kibo/factor/initial/wenjian"
	"maple/kibo/factor/initial/wenrou"
	"maple/kibo/factor/initial/wude"
	"maple/kibo/factor/initial/wujianbucui"
	"maple/kibo/factor/initial/wujuwushu"
	"maple/kibo/factor/initial/wusi"
	"maple/kibo/factor/initial/xianglezhuyi"
	"maple/kibo/factor/initial/xietiao"
	"maple/kibo/factor/initial/xingdongpai"
	"maple/kibo/factor/initial/xingguangyinli"
	"maple/kibo/factor/initial/yingtianerxing"
	"maple/kibo/factor/initial/yiwangwuqian"
	"maple/kibo/factor/initial/yonggan"
	"maple/kibo/factor/initial/yuehua"
	"maple/kibo/factor/initial/yukuai"
	"maple/kibo/factor/initial/zhuanzhu"
	"maple/kibo/factor/initial/zhudong"
)

// Rarity is the tier every registered factor carries: 22 factors come in 普通,
// 优良 and 卓越 and keep 卓越, the other 30 exist only as 卓越.
const Rarity = "卓越"

func Catalog() map[string]combat.Factor {
	definitions := []combat.Factor{
		yonggan.Definition,
		fenfa.Definition,
		yukuai.Definition,
		danshi.Definition,
		lingli.Definition,
		zhuanzhu.Definition,
		liluo.Definition,
		xingdongpai.Definition,
		wenjian.Definition,
		wusi.Definition,
		jiejian.Definition,
		kaixinguo.Definition,
		xietiao.Definition,
		congrong.Definition,
		kailang.Definition,
		laladui.Definition,
		wenrou.Definition,
		lixing.Definition,
		jianren.Definition,
		buqubunao.Definition,
		naixin.Definition,
		boai.Definition,
		xingguangyinli.Definition,
		xianglezhuyi.Definition,
		jiaoxiarufeng.Definition,
		yiwangwuqian.Definition,
		mengmengtianxin.Definition,
		haoyunchangzai.Definition,
		jufenghuashen.Definition,
		buhuabing.Definition,
		yingtianerxing.Definition,
		qinjinziran.Definition,
		guanghui.Definition,
		fengsuirenxin.Definition,
		zhudong.Definition,
		lianxue.Definition,
		wude.Definition,
		leibaoshizhe.Definition,
		wujuwushu.Definition,
		chengcherushui.Definition,
		sijierdong.Definition,
		chiyang.Definition,
		binghuojiaorong.Definition,
		yuehua.Definition,
		mianmianjudao.Definition,
		guore.Definition,
		leiyujiaojia.Definition,
		ruibukedang.Definition,
		wujianbucui.Definition,
		wanqiangdouzhi.Definition,
		weiguang.Definition,
		chaodaoti.Definition,
	}
	cards := make(map[string]combat.Factor, len(definitions))
	for _, def := range definitions {
		def.Rarity = Rarity
		cards[def.ID] = def
	}
	return cards
}
