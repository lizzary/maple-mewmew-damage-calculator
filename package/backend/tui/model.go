package tui

import (
	"math/rand/v2"
	"net"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

const (
	appTitle     = "枫糖喵喵 · 配队伤害计算器"
	maxEntries   = 2000
	updateLinger = 1600 * time.Millisecond
	toastFor     = 4 * time.Second
	margin       = 2 // columns left free at each side
)

type serverState int

const (
	stateRunning serverState = iota
	stateFailed
	stateUpdating
)

type page int

const (
	pageHome page = iota
	pageLog
	pageHelp
	pageCount
)

var pageNames = [pageCount]string{"主页", "日志", "帮助"}

// entry is one row of the log: a request, or a line from the log package.
type entry struct {
	at      time.Time
	request *Request
	text    string
}

// failed tells the rows the "errors only" filter keeps: requests answered with an
// error, and log lines that report a problem.
func (e entry) failed() bool {
	if e.request != nil {
		return e.request.Status >= 400
	}
	for _, word := range []string{"失败", "错误", "无法", "没有找到", "error", "fail"} {
		if strings.Contains(strings.ToLower(e.text), word) {
			return true
		}
	}
	return false
}

func (e entry) matches(q string) bool {
	if q == "" {
		return true
	}
	q = strings.ToLower(q)
	if e.request == nil {
		return strings.Contains(strings.ToLower(e.text), q)
	}
	r := e.request
	for _, s := range []string{r.Method, r.Path, r.Remote, endpoint(r.Path), itoa(r.Status)} {
		if strings.Contains(strings.ToLower(s), q) {
			return true
		}
	}
	return false
}

type counters struct {
	requests, simulate, probe, failed int
	perMinute                         map[int64]int // requests by Unix minute, for the activity chart
}

type toastKind int

const (
	toastInfo toastKind = iota
	toastGood
	toastWarn
	toastBad
)

type toast struct {
	text  string
	kind  toastKind
	until time.Time
}

type (
	requestMsg  Request
	logMsg      entry
	failedMsg   struct{ err error }
	updatingMsg struct{}
	tickMsg     time.Time
	blinkMsg    bool
	toastMsg    toast
)

type model struct {
	info  Info
	art   art
	ascii bool
	gl    glyphs
	th    theme
	open  func(url string) error
	lan   []string // this machine's IPv4 addresses, for wildcard listeners

	w, h         int
	started, now time.Time
	state        serverState
	failure      error

	entries []entry
	count   counters

	page     page
	homeView logView // the live tail under the home page
	logView  logView // the log page, with its filters
	prompt   prompt
	confirm  bool // "stop the service?" waits on the command line
	toast    toast
	blink    bool

	screen *canvas
	hits   []hit // what can be clicked in the last frame
}

func newModel(info Info, ascii bool, open func(string) error) *model {
	now := time.Now()
	m := &model{info: info, art: newArt(artSource), ascii: ascii, gl: newGlyphs(ascii), open: open, started: now, now: now, lan: lanAddresses(), w: 80, h: 24}
	m.th = newTheme(nil)
	m.logView.page = true
	return m
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(tick(), blinkLater(), tea.RequestBackgroundColor)
}

func tick() tea.Cmd {
	return tea.Every(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// blinkLater closes Maple's eyes after a few seconds, at uneven intervals.
func blinkLater() tea.Cmd {
	d := 3500*time.Millisecond + rand.N(3000*time.Millisecond)
	return tea.Tick(d, func(time.Time) tea.Msg { return blinkMsg(true) })
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.BackgroundColorMsg:
		m.th = newTheme(msg.Color)
	case tickMsg:
		m.now = time.Time(msg)
		return m, tick()
	case blinkMsg:
		m.blink = bool(msg)
		if m.blink {
			return m, tea.Tick(140*time.Millisecond, func(time.Time) tea.Msg { return blinkMsg(false) })
		}
		return m, blinkLater()
	case requestMsg:
		r := Request(msg)
		m.push(entry{at: r.Time, request: &r})
		m.tally(r)
	case logMsg:
		m.push(entry(msg))
	case failedMsg:
		m.state, m.failure = stateFailed, msg.err
		m.confirm = false
	case updatingMsg:
		m.state = stateUpdating
		m.confirm = false
		return m, tea.Tick(updateLinger, func(time.Time) tea.Msg { return tea.Quit() })
	case toastMsg:
		m.say(msg.text, msg.kind)
	case tea.PasteMsg:
		if !m.confirm && m.state == stateRunning {
			m.prompt.paste(msg.Content)
		}
	case tea.MouseWheelMsg:
		d := 0
		switch msg.Button {
		case tea.MouseWheelUp:
			d = 3
		case tea.MouseWheelDown:
			d = -3
		}
		m.view().scroll(m, d)
	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft && !m.confirm {
			for _, h := range m.hits {
				if msg.Y == h.y && msg.X >= h.x0 && msg.X < h.x1 {
					return m, h.act(m)
				}
			}
		}
	case tea.KeyPressMsg:
		m.now = time.Now()
		return m, m.key(msg)
	}
	return m, nil
}

func (m *model) say(text string, kind toastKind) {
	m.toast = toast{text: text, kind: kind, until: time.Now().Add(toastFor)}
}

// key handles one key press.
func (m *model) key(k tea.KeyPressMsg) tea.Cmd {
	s := k.String()
	switch m.state {
	case stateFailed:
		return tea.Quit // the failure stays on screen until any key
	case stateUpdating:
		if s == "ctrl+c" {
			return tea.Quit
		}
		return nil
	}
	if m.confirm {
		switch s {
		case "q", "enter", "y", "ctrl+c":
			return tea.Quit
		case "esc", "n":
			m.confirm = false
		}
		return nil
	}
	if m.page == pageLog && m.logView.finding {
		return m.logView.findKey(m, k)
	}
	if m.prompt.typing() {
		return m.prompt.key(m, k)
	}
	v := m.view()
	switch s {
	case "/":
		m.prompt.start()
	case "ctrl+c", "q":
		return m.askQuit()
	case "o":
		return m.openPage()
	case "l":
		m.page = pageLog
	case "?":
		m.page = pageHelp
	case "esc":
		m.page = pageHome
	case "tab":
		m.page = (m.page + 1) % pageCount
	case "shift+tab":
		m.page = (m.page + pageCount - 1) % pageCount
	case "1", "2", "3":
		m.page = page(s[0] - '1')
	case "c":
		m.clearLog()
	case "e":
		if m.page == pageLog {
			m.logView.setErrors(!m.logView.errors)
		}
	case "f", "ctrl+f":
		if m.page == pageLog {
			m.logView.finding = true
		}
	case "up", "k":
		v.scroll(m, 1)
	case "down", "j":
		v.scroll(m, -1)
	case "pgup", "b":
		v.scroll(m, max(1, v.rows-1))
	case "pgdown", "space":
		v.scroll(m, -max(1, v.rows-1))
	case "home", "g":
		v.scroll(m, len(m.entries))
	case "end", "G", "shift+g":
		v.follow()
	}
	return nil
}

// askQuit puts the question on the command line; a second q or Ctrl+C answers it.
func (m *model) askQuit() tea.Cmd {
	m.confirm = true
	m.prompt.clear()
	return nil
}

func (m *model) openPage() tea.Cmd {
	url := m.pageURL()
	if url == "" || m.open == nil {
		if m.info.Mode == ModeAPI {
			m.say("API 模式不提供页面，请打开单独部署的前端", toastInfo)
		}
		return nil
	}
	open := m.open
	return func() tea.Msg {
		if err := open(url); err != nil {
			return toastMsg{text: "无法打开浏览器：" + err.Error(), kind: toastBad}
		}
		return toastMsg{text: "已在浏览器中打开 " + url, kind: toastGood}
	}
}

func (m *model) clearLog() {
	m.entries = nil
	m.homeView.follow()
	m.logView.follow()
	m.say("日志已清空", toastInfo)
}

func (m *model) push(e entry) {
	m.entries = append(m.entries, e)
	if over := len(m.entries) - maxEntries; over > 0 {
		m.entries = append([]entry(nil), m.entries[over:]...)
	}
	// A view scrolled back stays on the rows it shows while new ones arrive below.
	for _, v := range []*logView{&m.homeView, &m.logView} {
		if v.back > 0 && v.keeps(e) {
			v.back++
			v.unseen++
		}
	}
}

func (m *model) tally(r Request) {
	m.count.requests++
	minute := r.Time.Unix() / 60
	if m.count.perMinute == nil {
		m.count.perMinute = map[int64]int{}
	}
	m.count.perMinute[minute]++
	for old := range m.count.perMinute {
		if old < minute-activityMinutes {
			delete(m.count.perMinute, old)
		}
	}
	switch {
	case r.Status >= 400:
		m.count.failed++
	case r.Path == "/api/simulate":
		m.count.simulate++
	case r.Path == "/api/probe":
		m.count.probe++
	}
}

// view is the log the scrolling keys move on this page.
func (m *model) view() *logView {
	if m.page == pageLog {
		return &m.logView
	}
	return &m.homeView
}

// logView is a window on the log: how far back it is scrolled (in rows; 0 follows new
// ones), how many rows it showed last, and on the log page its filters.
type logView struct {
	page    bool // the log page, whose filters apply
	back    int
	unseen  int // rows that arrived while scrolled back
	rows    int // set when drawn
	errors  bool
	finding bool
	query   []rune
}

func (v *logView) keeps(e entry) bool {
	if !v.page {
		return true
	}
	return (!v.errors || e.failed()) && e.matches(string(v.query))
}

func (v *logView) visible(m *model) []entry {
	if !v.page || (!v.errors && len(v.query) == 0) {
		return m.entries
	}
	var out []entry
	for _, e := range m.entries {
		if v.keeps(e) {
			out = append(out, e)
		}
	}
	return out
}

// scroll moves back (positive) or forward in time, stopping where the oldest row is at the top.
func (v *logView) scroll(m *model, d int) {
	v.back = max(0, min(v.back+d, len(v.visible(m))-max(1, v.rows)))
	if v.back == 0 {
		v.unseen = 0
	}
}

func (v *logView) follow() { v.back, v.unseen = 0, 0 }

func (v *logView) setErrors(on bool) {
	v.errors = on
	v.follow()
}

func (v *logView) findKey(m *model, k tea.KeyPressMsg) tea.Cmd {
	switch k.String() {
	case "esc":
		v.finding, v.query = false, nil
	case "enter":
		v.finding = false
	case "backspace":
		if len(v.query) > 0 {
			v.query = v.query[:len(v.query)-1]
		} else {
			v.finding = false
		}
	case "ctrl+c":
		v.finding = false
		return m.askQuit()
	default:
		if k.Text != "" && k.Mod&^tea.ModShift == 0 {
			v.query = append(v.query, []rune(k.Text)...)
		}
	}
	v.follow()
	return nil
}

// hit is a place in the frame that does something when clicked.
type hit struct {
	x0, x1, y int
	act       func(m *model) tea.Cmd
}

func (m *model) clickable(x0, x1, y int, act func(m *model) tea.Cmd) {
	m.hits = append(m.hits, hit{x0: x0, x1: x1, y: y, act: act})
}

// ---------------------------------------------------------------- addresses

// pageURL is the calculator page in local mode, opened on this machine.
func (m *model) pageURL() string {
	if m.info.Mode == ModeAPI || m.state != stateRunning {
		return ""
	}
	host, port := splitAddr(m.info.Addr)
	if wildcard(host) {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port)
}

// apiURL is where a separately deployed page sends its requests.
func (m *model) apiURL() string {
	host, port := splitAddr(m.info.Addr)
	if wildcard(host) {
		host = "127.0.0.1"
		if len(m.lan) > 0 {
			host = m.lan[0]
		}
	}
	return "http://" + net.JoinHostPort(host, port)
}

// lanURLs are up to two more addresses other devices can use, for a wildcard listener.
func (m *model) lanURLs() []string {
	host, port := splitAddr(m.info.Addr)
	if !wildcard(host) {
		return nil
	}
	var urls []string
	for _, ip := range m.lan {
		url := "http://" + net.JoinHostPort(ip, port)
		if m.info.Mode == ModeAPI && url == m.apiURL() {
			continue
		}
		urls = append(urls, url)
	}
	return urls[:min(2, len(urls))]
}

func splitAddr(addr string) (host, port string) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr, ""
	}
	return host, port
}

func wildcard(host string) bool {
	return host == "" || host == "0.0.0.0" || host == "::" || host == "[::]"
}

// lanAddresses lists this machine's IPv4 addresses that other devices can reach.
func lanAddresses() []string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var out []string
	for _, a := range addrs {
		if ip, ok := a.(*net.IPNet); ok && ip.IP.To4() != nil && !ip.IP.IsLoopback() && !ip.IP.IsLinkLocalUnicast() {
			out = append(out, ip.IP.String())
		}
	}
	return out
}
