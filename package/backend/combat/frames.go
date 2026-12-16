package combat

// FramesMS 将战斗子技能的 60 Hz 逻辑帧换算成时间轴毫秒，四舍五入到最近整数。
// 跨轨道的同一动作先合计帧数，避免分段取整。
func FramesMS(frames int) int {
	return (frames*1000 + 30) / 60
}
