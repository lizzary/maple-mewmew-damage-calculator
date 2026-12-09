// Package weapon contains the four- and five-star weapons from slot 1 of the
// CN_PC_3217420 hero-loadout equipment table. All professions can equip them.
package weapon

import (
	"maple/combat"
	"maple/items/weapon/anhualiaoluan"
	"maple/items/weapon/buxideyanguang"
	"maple/items/weapon/chaomingzhisheng"
	"maple/items/weapon/chaoxishengdian"
	"maple/items/weapon/chengqiliming"
	"maple/items/weapon/fengzhechuanduan"
	"maple/items/weapon/gumuzhiyu"
	"maple/items/weapon/hongliuzhinu"
	"maple/items/weapon/huiguangliehen"
	"maple/items/weapon/kuangyelieyang"
	"maple/items/weapon/leiji"
	"maple/items/weapon/liekongzhiji"
	"maple/items/weapon/lingkong"
	"maple/items/weapon/poxiaozhiguang"
	"maple/items/weapon/rantiezhixiang"
	"maple/items/weapon/shentingzhenyan"
	"maple/items/weapon/shuangxuewannian"
	"maple/items/weapon/wuguangdiyu"
	"maple/items/weapon/wuxiazhongren"
	"maple/items/weapon/xuntingduanyue"
	"maple/items/weapon/yunxiaofengyin"
	"maple/items/weapon/zhufengjinglan"
)

func Catalog() []combat.Gear {
	return []combat.Gear{
		poxiaozhiguang.Definition(),
		anhualiaoluan.Definition(),
		kuangyelieyang.Definition(),
		fengzhechuanduan.Definition(),
		chaomingzhisheng.Definition(),
		xuntingduanyue.Definition(),
		leiji.Definition(),
		yunxiaofengyin.Definition(),
		buxideyanguang.Definition(),
		shuangxuewannian.Definition(),
		wuguangdiyu.Definition(),
		gumuzhiyu.Definition(),
		huiguangliehen.Definition(),
		chaoxishengdian.Definition(),
		wuxiazhongren.Definition(),
		lingkong.Definition(),
		chengqiliming.Definition(),
		rantiezhixiang.Definition(),
		liekongzhiji.Definition(),
		zhufengjinglan.Definition(),
		shentingzhenyan.Definition(),
		hongliuzhinu.Definition(),
	}
}
