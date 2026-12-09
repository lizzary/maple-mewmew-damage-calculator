package tui

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// The pages share a frame: the page names at the top right, the command line on the
// second-to-last row and a line of keys (or a message) on the last.
//
//	home  Maple beside the name, state, addresses, counters and recent traffic;
//	      under them the live tail of the log
//	log   the whole log, to scroll and page back through, with filters
//	help  every command and key

func (m *model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.WindowTitle = appTitle
	if x, y, ok := m.cursor(); ok {
		cur := tea.NewCursor(x, y)
		cur.Shape = tea.CursorBar
		cur.Color = m.th.accent
		v.Cursor = cur
	}
	return v
}

func (m *model) render() string {
	m.hits = m.hits[:0]
	m.screen = m.screen.reset(max(1, m.w), max(1, m.h), m.gl.more)
	m.draw(m.screen)
	return m.screen.render()
}

func (m *model) draw(c *canvas) {
	if m.w < 30 || m.h < 8 {
		m.drawTiny(c)
		return
	}
	bottom := m.h - 2 // the command line
	switch m.page {
	case pageHome:
		m.drawHome(c, bottom)
	case pageLog:
		m.drawLogPage(c, bottom)
	case pageHelp:
		m.drawHelp(c, bottom)
	}
	m.drawCommandLine(c, bottom)
	m.drawHints(c, m.h-1)
	if m.prompt.menuOpen() && !m.confirm {
		m.drawMenu(c, bottom)
	}
}

// drawTiny fills a window too small for the frame: the name and state, then the log.
func (m *model) drawTiny(c *canvas) {
	x := c.fit(0, 0, m.w, "枫糖喵喵", m.th.pen(m.th.accent).bold())
	word, col := m.stateWord()
	c.fit(x+1, 0, m.w-x-1, word, m.th.pen(col))
	m.homeView.rows = max(0, m.h-1)
	m.drawEntries(c, &m.homeView, 0, 1, m.h, m.w, false)
}

// ---------------------------------------------------------------- home

type emblemSize int

const (
	emblemNone emblemSize = iota
	emblemMedium
	emblemLarge
)

// infoWidth is the room the details beside Maple need.
const infoWidth = 46

// emblemFor picks the largest Maple that leaves the log at least a few rows.
func (m *model) emblemFor(top, bottom int) emblemSize {
	fits := func(e emblem, logRows int) bool {
		return m.w >= margin+e.cols+4+infoWidth && top+e.rows+2+logRows <= bottom
	}
	switch {
	case fits(m.art.emblem(sizeLarge, m.ascii), 8):
		return emblemLarge
	case fits(m.art.emblem(sizeMedium, m.ascii), 4):
		return emblemMedium
	}
	return emblemNone
}

func (m *model) drawHome(c *canvas, bottom int) {
	top := 0
	if m.h >= 22 {
		top = 1
	}
	x, limit := margin, bottom-5 // without Maple the details leave the log four rows
	var art emblem
	switch m.emblemFor(top, bottom) {
	case emblemLarge:
		art = m.art.emblem(sizeLarge, m.ascii)
	case emblemMedium:
		art = m.art.emblem(sizeMedium, m.ascii)
	}
	if art.rows > 0 {
		m.drawEmblem(c, art, margin, top)
		x, limit = margin+art.cols+4, top+art.rows
	}
	y := m.drawInfo(c, x, top+min(1, art.rows/16), limit, art.rows > 0)
	logTop := max(y, top+art.rows) + 1
	if art.rows == 0 {
		logTop = y + 1
	}
	m.drawLogSection(c, logTop, bottom-1)
}

func (m *model) drawEmblem(c *canvas, e emblem, x, y int) {
	cells := e.cells[0]
	if m.blink && m.state == stateRunning {
		cells = e.cells[1]
	}
	colors := m.art.pic.colors
	for r, row := range cells {
		for i, cl := range row {
			if cl.fg == 0 && cl.bg == 0 {
				continue
			}
			var p pen
			if cl.fg != 0 {
				p.fg = colors[cl.fg]
			}
			if cl.bg != 0 {
				p.bg = colors[cl.bg]
			}
			c.cell(x+i, y+r, cl.glyph, p)
		}
	}
}

// drawTitle draws the name, the tagline and the version from x, keeping clear of the
// page names on the right, and returns where it ended.
func (m *model) drawTitle(c *canvas, x, y int) {
	right := m.w - margin - m.tabsWidth() - 3
	x = c.text(x, y, "枫糖喵喵", m.th.pen(m.th.accent).bold())
	if x+2+width("配队伤害计算器") <= right {
		x = c.text(x+2, y, "配队伤害计算器", m.th.pen(m.th.ink))
	}
	if v := m.info.Version; v != "" && x+2+width(v) <= right {
		c.text(x+2, y, v, m.th.pen(m.th.ink3))
	}
	m.drawTabs(c, y)
}

func (m *model) stateWord() (string, color.RGBA) {
	switch m.state {
	case stateFailed:
		return "启动失败", m.th.bad
	case stateUpdating:
		return "正在更新", m.th.warn
	}
	return "运行中", m.th.good
}

// drawInfo draws the details beside Maple (or across the top without her) from row y,
// never at or below limit, and returns the row after them.
func (m *model) drawInfo(c *canvas, x, y, limit int, roomy bool) int {
	right := m.w - margin
	w := right - x
	line := func(draw func(y int)) {
		if y < limit {
			draw(y)
		}
		y++
	}
	line(func(y int) { m.drawTitle(c, x, y) })
	// state, how long it has run and the mode
	line(func(y int) {
		word, col := m.stateWord()
		dot := m.gl.dot
		if m.state == stateUpdating {
			dot = m.gl.spinner[int(m.now.Sub(m.started)/time.Second)%len(m.gl.spinner)]
		}
		xx := c.text(x, y, dot, m.th.pen(col))
		xx = c.text(xx+1, y, word, m.th.pen(col))
		mode := "本地托管"
		if m.info.Mode == ModeAPI {
			mode = "API 模式"
		}
		rest := mode
		if m.state == stateRunning {
			rest = "已运行 " + uptime(m.now.Sub(m.started)) + m.gl.sep + mode
		}
		c.fit(xx, y, right-xx, m.gl.sep+rest, m.th.pen(m.th.ink3))
	})
	if roomy {
		y++
	}
	prose := func(text string, col color.RGBA) {
		for _, l := range wrapText(text, w) {
			line(func(y int) { c.text(x, y, l, m.th.pen(col)) })
		}
	}
	switch m.state {
	case stateFailed:
		y++
		prose(m.failure.Error(), m.th.bad)
		prose(failureHint(m.failure), m.th.ink2)
		return y
	case stateUpdating:
		y++
		prose("新版本已就绪，服务即将退出并自动重启。", m.th.warn)
		prose("网页会在新版本启动后自动刷新。", m.th.ink2)
		return y
	}
	// addresses: a quiet label column, then the values
	const labelW = 10
	row := func(label string, value func(x, y int)) {
		line(func(y int) {
			c.text(x, y, label, m.th.pen(m.th.ink3))
			value(x+labelW, y)
		})
	}
	if m.info.Mode == ModeAPI {
		url := m.apiURL()
		row("接口地址", func(x, y int) { c.fit(x, y, right-x, url, m.th.pen(m.th.ink).bold().to(url)) })
	} else {
		url := m.pageURL()
		row("本机", func(x, y int) {
			ex := c.fit(x, y, right-x, url, m.th.pen(m.th.ink).bold().to(url))
			if ex+9 <= right {
				kx := c.text(ex+3, y, "o", m.th.pen(m.th.accent).bold())
				c.text(kx+1, y, "打开", m.th.pen(m.th.ink3))
			}
		})
	}
	for i, url := range m.lanURLs() {
		label := ""
		if i == 0 {
			label = "局域网"
		}
		row(label, func(x, y int) { c.fit(x, y, right-x, url, m.th.pen(m.th.ink2).to(url)) })
	}
	if m.info.Mode == ModeAPI {
		for i, l := range wrapText("把接口地址填进前端 src/config/backend.js 后构建", w-labelW) {
			label := ""
			if i == 0 {
				label = "前端"
			}
			row(label, func(x, y int) { c.text(x, y, l, m.th.pen(m.th.ink2)) })
		}
	} else {
		row("前端目录", func(x, y int) { c.text(x, y, keepEnd(m.info.Frontend, right-x, m.gl.more), m.th.pen(m.th.ink2)) })
	}
	if roomy {
		y++
	}
	// counters
	line(func(y int) { m.drawStats(c, x, y, right) })
	// recent traffic, when the column beside Maple has room for it
	chartRows := 4
	if limit-y >= 14 {
		chartRows = 8
	}
	if roomy && limit-y >= chartRows+2 {
		y++
		for _, l := range m.activity(min(w, activityMinutes), chartRows) {
			line(func(y int) { m.drawSegs(c, x, y, right, l) })
		}
	}
	return y
}

func (m *model) drawStats(c *canvas, x, y, right int) {
	type stat struct {
		label string
		n     int
		col   color.RGBA
	}
	stats := []stat{{"请求", m.count.requests, m.th.ink}, {"计算", m.count.simulate, m.th.ink}, {"排轴校验", m.count.probe, m.th.ink}}
	if m.count.failed > 0 {
		stats = append(stats, stat{"出错", m.count.failed, m.th.bad})
	}
	for i, s := range stats {
		text := strconv.Itoa(s.n)
		if x+width(s.label)+1+width(text) > right {
			return
		}
		if i > 0 {
			x += 3
		}
		x = c.text(x, y, s.label, m.th.pen(m.th.ink3))
		x = c.text(x+1, y, text, m.th.pen(s.col))
	}
}

// activityMinutes is how far back the traffic chart reaches.
const activityMinutes = 30

// seg is a run of text in one look.
type seg struct {
	s string
	p pen
}

// activity charts requests per minute over the last half hour, newest on the right,
// rows tall under a caption. Bars use eighth blocks, or on consoles that draw those
// double wide, whole cells in the accent colour.
func (m *model) activity(cols, rows int) [][]seg {
	now := m.now.Unix() / 60
	counts := make([]int, cols)
	peak := 0
	for i := range counts {
		counts[i] = m.count.perMinute[now-int64(cols-1-i)]
		peak = max(peak, counts[i])
	}
	note := fmt.Sprintf("近 %d 分钟", cols)
	if peak > 0 {
		note = fmt.Sprintf("最高 %d 次/分", peak)
	}
	gap := max(1, cols-width("请求活动")-width(note))
	out := [][]seg{{{"请求活动", m.th.pen(m.th.ink2)}, {strings.Repeat(" ", gap), pen{}}, {note, m.th.pen(m.th.ink3)}}}
	units := 8
	if m.gl.bars == nil {
		units = 1
	}
	for r := range rows {
		var line []seg
		for _, v := range counts {
			h := 0
			if v > 0 {
				h = max(1, (v*rows*units+peak-1)/peak)
			}
			switch fill := min(units, max(0, h-(rows-1-r)*units)); {
			case fill == 0 && r == rows-1:
				base := "▁"
				if m.gl.bars == nil {
					base = "."
				}
				line = append(line, seg{base, m.th.pen(m.th.rule)})
			case fill == 0:
				line = append(line, seg{" ", pen{}})
			case m.gl.bars == nil:
				line = append(line, seg{" ", pen{bg: m.th.accent}})
			default:
				line = append(line, seg{m.gl.bars[fill-1], m.th.pen(m.th.accent)})
			}
		}
		out = append(out, line)
	}
	return out
}

// drawLogSection draws the home page's live tail: a titled rule, then the newest
// rows down to row limit.
func (m *model) drawLogSection(c *canvas, y, limit int) {
	if y > limit {
		return
	}
	v := &m.homeView
	tx := c.text(margin, y, "请求记录", m.th.pen(m.th.ink2).bold())
	tx = c.text(tx+2, y, strconv.Itoa(len(m.entries))+" 条", m.th.pen(m.th.ink3))
	status := m.followStatus(v)
	sx := m.w - margin - width(status.s)
	c.repeat(tx+1, y, max(0, sx-tx-2), m.gl.rule, m.th.pen(m.th.rule))
	c.text(sx, y, status.s, status.p)
	v.rows = max(0, limit-y)
	m.drawEntries(c, v, margin, y+1, limit+1, m.w-2*margin, false)
}

// followStatus says whether a view follows new rows or was scrolled back.
func (m *model) followStatus(v *logView) seg {
	switch {
	case v.back == 0:
		return seg{m.gl.dot + " 实时", m.th.pen(m.th.good)}
	case v.unseen > 0:
		return seg{fmt.Sprintf("%s %d 条新记录%sEnd 回到最新", m.gl.down, v.unseen, m.gl.sep), m.th.pen(m.th.accent)}
	}
	return seg{"已暂停" + m.gl.sep + "End 回到最新", m.th.pen(m.th.warn)}
}

// drawEntries draws a view's rows between rows top and end (exclusive), newest at the
// bottom, or a hint while there are none.
func (m *model) drawEntries(c *canvas, v *logView, x, top, end, w int, named bool) {
	rows := end - top
	if rows <= 0 {
		return
	}
	list := v.visible(m)
	v.back = max(0, min(v.back, len(list)-rows))
	if len(list) == 0 {
		var hint []seg
		switch {
		case len(m.entries) > 0:
			hint = []seg{{"没有符合条件的记录", m.th.pen(m.th.ink3)}}
		case m.state == stateFailed:
			hint = []seg{{"服务没有启动", m.th.pen(m.th.ink3)}}
		case m.pageURL() != "":
			hint = []seg{{"在浏览器打开 ", m.th.pen(m.th.ink3)}, {m.pageURL(), m.th.pen(m.th.ink)}, {" 开始使用，或按 ", m.th.pen(m.th.ink3)}, {"o", m.th.pen(m.th.accent).bold()}, {" 直接打开", m.th.pen(m.th.ink3)}}
		default:
			hint = []seg{{"等待请求" + m.gl.more, m.th.pen(m.th.ink3)}}
		}
		hw := 0
		for _, s := range hint {
			hw += width(s.s)
		}
		m.drawSegs(c, x+max(0, (w-hw)/2), top+(rows-1)/2, x+w, hint)
		return
	}
	shown := list[max(0, len(list)-v.back-rows) : len(list)-v.back]
	y := end - len(shown)
	if len(shown) < rows {
		y = top // a short log starts at the top, like any page
	}
	for _, e := range shown {
		m.drawSegs(c, x, y, x+w, m.entrySegs(e, w))
		y++
	}
}

// Log columns: time, method, status, duration, kind, path and, when there is room,
// the client address against the right edge.
const (
	colMethod = 7
	colStatus = 4
	colTook   = 8
	colKind   = 8
	remoteMin = 75 // narrower logs leave the client address out
)

func (m *model) columnNames(w int) []seg {
	f := m.th.pen(m.th.ink4)
	left := pad("时间", 8) + "  " + pad("方法", colMethod) + pad("状态", colStatus) + padLeft("耗时", colTook) + "   " + pad("类型", colKind) + "  " + "路径"
	if w >= remoteMin {
		return []seg{{left, f}, {strings.Repeat(" ", max(1, w-width(left)-width("来源"))), pen{}}, {"来源", f}}
	}
	return []seg{{left, f}}
}

func (m *model) entrySegs(e entry, w int) []seg {
	th := m.th
	out := []seg{{e.at.Format("15:04:05"), th.pen(th.ink4)}, {"  ", pen{}}}
	if e.request == nil {
		col := th.ink2
		if e.failed() {
			col = th.warn
		}
		return append(out, seg{truncate(e.text, w-10, m.gl.more), th.pen(col)})
	}
	r := e.request
	method := th.pen(th.ink3)
	switch r.Method {
	case "GET", "HEAD":
		method = th.pen(th.sky)
	case "POST":
		method = th.pen(th.accent)
	}
	status := th.pen(th.good)
	switch {
	case r.Status >= 500:
		status = th.pen(th.bad)
	case r.Status >= 400:
		status = th.pen(th.warn)
	case r.Status >= 300:
		status = th.pen(th.sky)
	}
	out = append(out,
		seg{pad(r.Method, colMethod), method},
		seg{pad(strconv.Itoa(r.Status), colStatus), status},
		seg{padLeft(duration(r.Duration), colTook), th.pen(th.ink3)},
		seg{"   " + pad(endpoint(r.Path), colKind) + "  ", th.pen(th.ink)},
	)
	used := 0
	for _, s := range out {
		used += width(s.s)
	}
	room := w - used
	if w >= remoteMin {
		room -= width(r.Remote) + 2
	}
	path := truncate(r.Path, max(0, room), m.gl.more)
	out = append(out, seg{path, th.pen(th.ink2)})
	if w >= remoteMin {
		out = append(out, seg{strings.Repeat(" ", max(2, w-used-width(path)-width(r.Remote))), pen{}}, seg{r.Remote, th.pen(th.ink4)})
	}
	return out
}

func (m *model) drawSegs(c *canvas, x, y, right int, segs []seg) {
	for _, s := range segs {
		if x >= right {
			return
		}
		if width(s.s) > right-x {
			c.text(x, y, truncate(s.s, right-x, m.gl.more), s.p)
			return
		}
		x = c.text(x, y, s.s, s.p)
	}
}

// ---------------------------------------------------------------- log and help pages

// drawPageHeader is the top of the log and help pages: the name and the page's, and
// the page names. It returns the first row below it.
func (m *model) drawPageHeader(c *canvas, title string) int {
	y := 0
	if m.h >= 20 {
		y = 1
	}
	x := c.text(margin, y, "枫糖喵喵", m.th.pen(m.th.accent).bold())
	x = c.text(x, y, m.gl.sep, m.th.pen(m.th.ink4))
	c.text(x, y, title, m.th.pen(m.th.ink2))
	m.drawTabs(c, y)
	return y + 2
}

func (m *model) drawLogPage(c *canvas, bottom int) {
	y := m.drawPageHeader(c, "日志")
	v := &m.logView
	// filters, the find field and where the view stands
	x := margin
	for i, name := range []string{"全部", "只看出错"} {
		on := (i == 1) == v.errors
		p := m.th.pen(m.th.ink3)
		if on {
			p = m.th.pen(m.th.accent).bold()
		}
		if i > 0 {
			x += 3
		}
		start := x
		if m.ascii && on {
			name = "[" + name + "]"
		}
		x = c.text(x, y, name, p)
		errors := i == 1
		m.clickable(start, x, y, func(m *model) tea.Cmd { m.logView.setErrors(errors); return nil })
	}
	if v.finding || len(v.query) > 0 {
		fx := c.text(x+5, y, "查找", m.th.pen(m.th.ink3))
		c.text(fx+1, y, string(v.query), m.th.pen(m.th.accent))
	}
	status := m.followStatus(v)
	list := v.visible(m)
	count := fmt.Sprintf("%d 条", len(list))
	if len(list) != len(m.entries) {
		count = fmt.Sprintf("%d / %d 条", len(list), len(m.entries))
	}
	sx := c.right(m.w-margin, y, status.s, status.p)
	c.right(sx-3, y, count, m.th.pen(m.th.ink3))
	y += 2
	w := m.w - 2*margin
	if y < bottom-1 {
		m.drawSegs(c, margin, y, margin+w, m.columnNames(w))
		y++
	}
	v.rows = max(0, bottom-1-y)
	m.drawEntries(c, v, margin, y, bottom-1, w, true)
	// how much lies above the view
	if v.rows > 0 && len(list) > v.rows {
		above := len(list) - v.rows - v.back
		if above > 0 && v.back > 0 {
			c.right(m.w-margin, bottom-1, fmt.Sprintf("%s %d 条更早", m.gl.up, above), m.th.pen(m.th.ink4))
		}
	}
}

var keyHelp = [][2]string{
	{"/", "输入命令"},
	{"o", "在浏览器中打开计算器页面"},
	{"l", "打开日志"},
	{"↑ ↓  PgUp PgDn", "滚动、翻页查看更早的记录"},
	{"Home End", "最早的记录、回到最新"},
	{"e  f", "日志页：只看出错、查找"},
	{"c", "清空日志"},
	{"Tab  1–3", "切换页面"},
	{"Esc", "回到主页"},
	{"q  Ctrl+C", "停止服务并退出（再按一次确认）"},
}

func (m *model) drawHelp(c *canvas, bottom int) {
	y := m.drawPageHeader(c, "帮助")
	two := m.w >= 110
	colW := m.w - 2*margin
	if two {
		colW = (m.w - 2*margin - 6) / 2
	}
	section := func(x, y int, title string) int {
		tx := c.text(x, y, title, m.th.pen(m.th.ink2).bold())
		c.repeat(tx+1, y, x+colW-tx-1, m.gl.rule, m.th.pen(m.th.rule))
		return y + 1
	}
	list := func(x, y int, rows [][2]string) int {
		kw := 0
		for _, r := range rows {
			kw = max(kw, width(r[0]))
		}
		for _, r := range rows {
			if y >= bottom-1 {
				break
			}
			c.text(x, y, r[0], m.th.pen(m.th.ink))
			for _, l := range wrapText(r[1], colW-kw-3) {
				if y >= bottom-1 {
					break
				}
				c.text(x+kw+3, y, l, m.th.pen(m.th.ink3))
				y++
			}
		}
		return y
	}
	var cmds [][2]string
	for _, cmd := range commands {
		cmds = append(cmds, [2]string{commandSuggestion(cmd, 0).syntax, cmd.desc})
	}
	cy := list(margin, section(margin, y, "命令"), cmds)
	kx, ky := margin, cy+1
	if two {
		kx, ky = margin+colW+6, y
	}
	keys := keyHelp
	if m.ascii {
		keys = append([][2]string(nil), keyHelp...)
		keys[3][0], keys[7][0] = "Up Dn  PgUp PgDn", "Tab  1-3"
	}
	if ky < bottom-1 {
		list(kx, section(kx, ky, "快捷键"), keys)
	}
}

// ---------------------------------------------------------------- shared parts

// tabsWidth is how wide the page names are drawn.
func (m *model) tabsWidth() int {
	w := 0
	for i, name := range pageNames {
		if i > 0 {
			w += 3
		}
		w += width(name) + 2
	}
	return w
}

// drawTabs draws the page names against the right margin, the current one bright.
func (m *model) drawTabs(c *canvas, y int) {
	x := m.w - margin - m.tabsWidth()
	for i, name := range pageNames {
		if i > 0 {
			x += 3
		}
		start := x
		cur := page(i) == m.page
		x = c.text(x, y, strconv.Itoa(i+1), m.th.pen(m.th.ink4)) + 1
		p := m.th.pen(m.th.ink3)
		if cur {
			p = m.th.pen(m.th.accent).bold()
		}
		x = c.text(x, y, name, p)
		pg := page(i)
		m.clickable(start, x, y, func(m *model) tea.Cmd { m.page = pg; return nil })
	}
}

// drawCommandLine draws the command line, or the question waiting there.
func (m *model) drawCommandLine(c *canvas, y int) {
	x0, w := margin-1, m.w-2*(margin-1)
	if m.confirm {
		bg := mix(m.th.bg, m.th.warn, 0.16)
		c.fill(x0, y, w, 1, pen{bg: bg})
		x := c.text(x0+1, y, "停止服务并退出？", pen{fg: m.th.ink, bg: bg}.bold())
		c.textIn(x+2, y, x0+w-1, truncate("再按一次 q 或 Enter 停止，Esc 取消", x0+w-1-(x+2), m.gl.more), pen{fg: m.th.ink2, bg: bg})
		return
	}
	bg := m.th.field
	c.fill(x0, y, w, 1, pen{bg: bg})
	if m.state != stateRunning {
		return
	}
	c.text(x0+1, y, m.gl.prompt, pen{fg: m.th.accent, bg: bg}.bold())
	tx := x0 + 3
	if !m.prompt.typing() {
		c.text(tx, y, "输入 / 使用命令", pen{fg: m.th.ink4, bg: bg})
		return
	}
	text := string(m.prompt.text)
	end := c.textIn(tx, y, x0+w-1, text, pen{fg: m.th.ink, bg: bg})
	// the rest of the chosen suggestion, faint (→ or Tab takes it)
	if m.prompt.menuOpen() && m.prompt.cur == len(m.prompt.text) {
		if s := suggestions(text); m.prompt.sel < len(s) {
			if rest, ok := strings.CutPrefix(s[m.prompt.sel].text, strings.ToLower(text)); ok && rest != "" {
				c.textIn(end, y, x0+w-1, rest, pen{fg: m.th.ink4, bg: bg})
			}
		}
	}
}

// cursor is where the terminal's cursor shows: in the command line while a command is
// typed, or after the find text on the log page.
func (m *model) cursor() (int, int, bool) {
	if m.confirm || m.w < 30 || m.h < 8 || m.state != stateRunning {
		return 0, 0, false
	}
	if m.page == pageLog && m.logView.finding {
		y := 0
		if m.h >= 20 {
			y = 1
		}
		x := margin + width("全部") + 3 + width("只看出错") + 5 + width("查找") + 1 + width(string(m.logView.query))
		if m.ascii {
			x += 2 // the brackets around the chosen filter
		}
		return x, y + 2, true
	}
	if !m.prompt.typing() {
		return 0, 0, false
	}
	return margin + 2 + width(string(m.prompt.text[:m.prompt.cur])), m.h - 2, true
}

// drawHints draws the bottom line: a message when there is one, otherwise the keys
// that matter here.
func (m *model) drawHints(c *canvas, y int) {
	x := margin
	switch {
	case m.state == stateFailed:
		c.fit(x, y, m.w-2*margin, "按任意键退出", m.th.pen(m.th.bad))
		return
	case m.state == stateUpdating:
		c.fit(x, y, m.w-2*margin, "正在交给更新程序"+m.gl.more, m.th.pen(m.th.warn))
		return
	case m.toast.text != "" && time.Now().Before(m.toast.until):
		mark, col := m.gl.dot, m.th.good
		switch m.toast.kind {
		case toastInfo:
			mark, col = "·", m.th.ink3
			if m.ascii {
				mark = "-"
			}
		case toastWarn:
			mark, col = "!", m.th.warn
		case toastBad:
			mark, col = "x", m.th.bad
		}
		x = c.text(x, y, mark, m.th.pen(col).bold())
		c.fit(x+1, y, m.w-margin-x-1, m.toast.text, m.th.pen(m.th.ink2))
		return
	case m.confirm:
		m.drawKeys(c, x, y, "q 停止服务"+m.gl.sep+"Enter 停止服务"+m.gl.sep+"Esc 取消")
		return
	case m.prompt.typing():
		m.drawKeys(c, x, y, m.gl.up+m.gl.down+" 选择"+m.gl.sep+"Tab 补全"+m.gl.sep+"Enter 执行"+m.gl.sep+"Esc 取消")
		return
	case m.page == pageLog && m.logView.finding:
		m.drawKeys(c, x, y, "输入文字筛选"+m.gl.sep+"Enter 完成"+m.gl.sep+"Esc 清除")
		return
	}
	var keys []string
	switch m.page {
	case pageHome:
		if m.pageURL() != "" {
			keys = append(keys, "o 打开页面")
		}
		keys = append(keys, "l 日志", m.gl.up+m.gl.down+" 滚动", "/ 命令", "? 帮助", "q 退出")
	case pageLog:
		keys = append(keys, m.gl.up+m.gl.down+" 滚动", "PgUp/PgDn 翻页", "End 最新", "e 只看出错", "f 查找", "c 清空", "Esc 返回", "q 退出")
	case pageHelp:
		keys = append(keys, "Esc 返回", "/ 命令", "q 退出")
	}
	// Narrow windows drop keys from the end, but always show how to quit.
	for len(keys) > 2 && width(strings.Join(keys, m.gl.sep)) > m.w-2*margin {
		keys = append(keys[:len(keys)-2], keys[len(keys)-1])
	}
	m.drawKeys(c, x, y, strings.Join(keys, m.gl.sep))
}

// drawKeys draws "key what · key what": keys brighter than what they do.
func (m *model) drawKeys(c *canvas, x, y int, s string) {
	right := m.w - margin
	for i, part := range strings.Split(s, m.gl.sep) {
		if i > 0 {
			if x+width(m.gl.sep) > right {
				return
			}
			x = c.text(x, y, m.gl.sep, m.th.pen(m.th.ink4))
		}
		key, desc, _ := strings.Cut(part, " ")
		if x+width(part) > right {
			return
		}
		x = c.text(x, y, key, m.th.pen(m.th.ink2))
		if desc != "" {
			x = c.text(x+1, y, desc, m.th.pen(m.th.ink3))
		}
	}
}

// drawMenu draws the command menu just above the command line, on its colour.
func (m *model) drawMenu(c *canvas, bottom int) {
	sugg := suggestions(string(m.prompt.text))
	rows := min(len(sugg), 6, bottom-1)
	if rows <= 0 {
		return
	}
	p := &m.prompt
	p.sel = min(p.sel, len(sugg)-1)
	first := max(0, min(p.sel-rows+1, len(sugg)-rows))
	synW := 0
	for _, s := range sugg {
		synW = max(synW, width(s.syntax))
	}
	x0, w := margin-1, m.w-2*(margin-1)
	top := bottom - rows
	c.fill(x0, top, w, rows, pen{bg: m.th.field})
	for i := 0; i < rows; i++ {
		idx := first + i
		s := sugg[idx]
		y := top + i
		bg := m.th.field
		if idx == p.sel {
			bg = m.th.select_
			c.fill(x0, y, w, 1, pen{bg: bg})
			c.text(x0+1, y, m.gl.prompt, pen{fg: m.th.accent, bg: bg}.bold())
		}
		m.clickable(x0, x0+w, y, func(m *model) tea.Cmd {
			m.prompt.sel = idx
			return m.prompt.key(m, tea.KeyPressMsg{Code: tea.KeyEnter})
		})
		x := x0 + 3
		matched := min(s.match, len(s.syntax))
		c.text(x, y, s.syntax[:matched], pen{fg: m.th.accent, bg: bg})
		c.text(x+matched, y, s.syntax[matched:], pen{fg: m.th.ink, bg: bg})
		if dx := x + synW + 3; dx < x0+w-4 {
			c.textIn(dx, y, x0+w-1, truncate(s.desc, x0+w-1-dx, m.gl.more), pen{fg: m.th.ink3, bg: bg})
		}
	}
}

// ---------------------------------------------------------------- text helpers

func padLeft(s string, w int) string {
	if d := w - width(s); d > 0 {
		return strings.Repeat(" ", d) + s
	}
	return s
}

func itoa(n int) string { return strconv.Itoa(n) }

// wrapText breaks plain text into lines of at most width cells: between Chinese
// characters or at spaces, never inside a Latin word such as -addr, and never starting
// a line with closing punctuation.
func wrapText(text string, w int) []string {
	if w <= 0 {
		return nil
	}
	var tokens []string
	for _, r := range text {
		switch {
		case r == ' ':
			tokens = append(tokens, " ")
		case strings.ContainsRune("，。、：；！？）」』", r) && len(tokens) > 0:
			tokens[len(tokens)-1] += string(r)
		case r > 0x2e7f:
			tokens = append(tokens, string(r))
		case len(tokens) > 0 && tokens[len(tokens)-1] != " " && []rune(tokens[len(tokens)-1])[0] <= 0x2e7f:
			tokens[len(tokens)-1] += string(r)
		default:
			tokens = append(tokens, string(r))
		}
	}
	var lines []string
	var line string
	for _, tok := range tokens {
		if tok == " " && line == "" {
			continue
		}
		if line != "" && width(line+tok) > w {
			lines = append(lines, strings.TrimRight(line, " "))
			line = ""
			if tok == " " {
				continue
			}
		}
		line += tok
	}
	if line = strings.TrimRight(line, " "); line != "" {
		lines = append(lines, line)
	}
	return lines
}

func endpoint(path string) string {
	switch path {
	case "/api/catalog":
		return "图鉴数据"
	case "/api/simulate":
		return "伤害计算"
	case "/api/probe":
		return "排轴校验"
	case "/api/update/check":
		return "检查更新"
	case "/api/update":
		return "安装更新"
	case "/api/version":
		return "程序版本"
	}
	if strings.HasPrefix(path, "/api") {
		return "接口"
	}
	return "打开页面"
}

func duration(d time.Duration) string {
	switch {
	case d < time.Millisecond:
		return "<1 ms"
	case d < time.Second:
		return strconv.Itoa(int(d/time.Millisecond)) + " ms"
	}
	return strconv.FormatFloat(d.Seconds(), 'f', 1, 64) + " s"
}

func uptime(d time.Duration) string {
	d = d.Round(time.Second)
	h, mnt, s := int(d.Hours()), int(d.Minutes())%60, int(d.Seconds())%60
	if h >= 24 {
		return fmt.Sprintf("%d 天 %02d:%02d:%02d", h/24, h%24, mnt, s)
	}
	return fmt.Sprintf("%02d:%02d:%02d", h, mnt, s)
}

func failureHint(err error) string {
	if strings.Contains(err.Error(), "address already in use") || strings.Contains(err.Error(), "Only one usage") || strings.Contains(err.Error(), "bind:") {
		return "这个端口已被占用，可能已经有一个计算器在运行。关掉它，或在 config.toml 的 addr、启动参数 -addr 中换一个端口。"
	}
	return "请检查 config.toml 与启动参数后重新启动。"
}
