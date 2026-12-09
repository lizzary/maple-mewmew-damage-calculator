package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// command is one slash command. Arguments, when a command takes them, are a fixed choice.
type command struct {
	name, desc string
	args       []string
	argDesc    []string
	optional   bool // the command also runs without an argument
}

// commands, in the order the menu and the help page list them.
var commands = []command{
	{name: "log", desc: "打开日志，翻看更早的记录", args: []string{"errors", "all"}, argDesc: []string{"只看出错的请求与日志", "显示全部记录"}, optional: true},
	{name: "home", desc: "回到主页"},
	{name: "open", desc: "在浏览器中打开计算器页面"},
	{name: "clear", desc: "清空日志"},
	{name: "help", desc: "全部命令与快捷键"},
	{name: "quit", desc: "停止服务并退出"},
}

// suggestion is one line of the command menu.
type suggestion struct {
	text   string // what the command line becomes
	syntax string // how the menu shows it ("/log [errors|all]")
	desc   string
	match  int  // how many leading characters of syntax match what was typed
	ready  bool // Enter runs it as it is
}

// prompt is the command line at the bottom of every page. Typing "/" opens it; single
// keys on an empty line are shortcuts.
type prompt struct {
	text    []rune
	cur     int
	menu    bool // the menu is open (typing opens it; Esc and history close it)
	sel     int
	history []string
	hist    int // position while browsing the history (== len(history) when not browsing)
	draft   string
}

func (p *prompt) typing() bool   { return len(p.text) > 0 }
func (p *prompt) menuOpen() bool { return p.menu && p.typing() }

func (p *prompt) start() {
	p.set("/")
	p.menu, p.sel = true, 0
	p.hist = len(p.history)
}

func (p *prompt) set(s string) {
	p.text = []rune(s)
	p.cur = len(p.text)
}

func (p *prompt) clear() {
	p.text, p.cur, p.menu, p.sel = nil, 0, false, 0
	p.hist = len(p.history)
}

func (p *prompt) insert(r []rune) {
	t := append([]rune{}, p.text[:p.cur]...)
	t = append(t, r...)
	p.text = append(t, p.text[p.cur:]...)
	p.cur += len(r)
	p.menu, p.sel = true, 0
}

func (p *prompt) paste(s string) {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\n", " ")
	if s == "" || (!p.typing() && !strings.HasPrefix(s, "/")) {
		return // pasting outside a command means nothing
	}
	p.insert([]rune(s))
}

// recall steps through earlier commands: -1 older, +1 newer.
func (p *prompt) recall(d int) {
	if len(p.history) == 0 {
		return
	}
	if p.hist == len(p.history) {
		p.draft = string(p.text)
	}
	p.hist = min(max(p.hist+d, 0), len(p.history))
	if p.hist == len(p.history) {
		p.set(p.draft)
	} else {
		p.set(p.history[p.hist])
	}
	p.menu = false
}

func (p *prompt) remember(s string) {
	if n := len(p.history); n == 0 || p.history[n-1] != s {
		p.history = append(p.history, s)
		if len(p.history) > 100 {
			p.history = p.history[1:]
		}
	}
	p.hist = len(p.history)
}

// key edits the command line.
func (p *prompt) key(m *model, k tea.KeyPressMsg) tea.Cmd {
	sugg := suggestions(string(p.text))
	switch k.String() {
	case "esc":
		if p.menuOpen() && len(p.text) > 1 {
			p.menu = false
			return nil
		}
		p.clear()
	case "enter":
		line := string(p.text)
		if p.menuOpen() && p.sel < len(sugg) {
			s := sugg[p.sel]
			if !s.ready {
				p.set(s.text)
				p.sel = 0
				return nil
			}
			line = s.text
		}
		p.clear()
		return m.run(line)
	case "tab", "right":
		if p.cur == len(p.text) && p.menuOpen() && p.sel < len(sugg) {
			p.set(sugg[p.sel].text)
			p.sel = 0
		} else if k.String() == "right" {
			p.cur = min(len(p.text), p.cur+1)
		}
	case "up":
		// Right after the slash, ↑ brings back the last command rather than walking the menu.
		if string(p.text) == "/" && len(p.history) > 0 {
			p.recall(-1)
			return nil
		}
		if p.menuOpen() && len(sugg) > 0 {
			p.sel = (p.sel + len(sugg) - 1) % len(sugg)
			return nil
		}
		p.recall(-1)
	case "down":
		if p.menuOpen() && len(sugg) > 0 {
			p.sel = (p.sel + 1) % len(sugg)
			return nil
		}
		p.recall(1)
	case "left":
		p.cur = max(0, p.cur-1)
	case "home", "ctrl+a":
		p.cur = 0
	case "end", "ctrl+e":
		p.cur = len(p.text)
	case "backspace":
		if p.cur > 0 {
			p.text = append(p.text[:p.cur-1], p.text[p.cur:]...)
			p.cur--
			p.menu, p.sel = true, 0
		}
		if len(p.text) == 0 {
			p.clear()
		}
	case "delete":
		if p.cur < len(p.text) {
			p.text = append(p.text[:p.cur], p.text[p.cur+1:]...)
			p.menu, p.sel = true, 0
		}
	case "ctrl+u":
		p.clear()
	case "ctrl+c":
		p.clear()
		return m.askQuit()
	default:
		if k.Text != "" && k.Mod&^tea.ModShift == 0 {
			p.insert([]rune(k.Text))
		}
	}
	return nil
}

// suggestions lists what the command line could become, best first.
func suggestions(text string) []suggestion {
	line := strings.ToLower(strings.TrimLeft(text, " "))
	if !strings.HasPrefix(line, "/") {
		return nil
	}
	name, arg, hasArg := strings.Cut(line[1:], " ")
	arg = strings.TrimSpace(arg)
	var out []suggestion
	if !hasArg {
		for _, c := range commands {
			if strings.HasPrefix(c.name, name) {
				out = append(out, commandSuggestion(c, len(name)))
			}
		}
		if name != "" {
			for _, c := range commands {
				if !strings.HasPrefix(c.name, name) && strings.Contains(c.name, name) {
					out = append(out, commandSuggestion(c, 0))
				}
			}
		}
		return out
	}
	c, ok := findCommand(name)
	if !ok {
		return nil
	}
	if c.optional && arg == "" {
		out = append(out, suggestion{text: "/" + c.name, syntax: "/" + c.name, desc: c.desc, match: len(c.name) + 1, ready: true})
	}
	for i, a := range c.args {
		if strings.HasPrefix(a, arg) {
			full := "/" + c.name + " " + a
			out = append(out, suggestion{text: full, syntax: full, desc: c.argDesc[i], match: len(c.name) + 2 + len(arg), ready: true})
		}
	}
	return out
}

func commandSuggestion(c command, match int) suggestion {
	s := suggestion{text: "/" + c.name, syntax: "/" + c.name, desc: c.desc, match: match + 1, ready: len(c.args) == 0 || c.optional}
	if len(c.args) > 0 {
		if c.optional {
			s.syntax += " [" + strings.Join(c.args, "|") + "]"
		} else {
			s.syntax += " " + strings.Join(c.args, "|")
			s.text += " "
		}
	}
	return s
}

// findCommand finds a command by name or by a beginning only it has (/he means /help).
func findCommand(name string) (command, bool) {
	var found []command
	for _, c := range commands {
		if c.name == name {
			return c, true
		}
		if strings.HasPrefix(c.name, name) {
			found = append(found, c)
		}
	}
	if len(found) == 1 && name != "" {
		return found[0], true
	}
	return command{}, false
}

// run carries out a command line.
func (m *model) run(line string) tea.Cmd {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}
	m.prompt.remember(line)
	name, arg, _ := strings.Cut(strings.TrimPrefix(strings.ToLower(line), "/"), " ")
	arg = strings.TrimSpace(arg)
	c, ok := findCommand(name)
	if !ok || !strings.HasPrefix(line, "/") {
		m.say("没有 "+strings.Fields(line)[0]+" 这个命令，输入 /help 查看全部命令", toastWarn)
		return nil
	}
	if arg != "" && !contains(c.args, arg) {
		if len(c.args) == 0 {
			m.say("/"+c.name+" 不需要参数", toastWarn)
		} else {
			m.say("/"+c.name+" 后面可以接 "+strings.Join(c.args, " 或 "), toastWarn)
		}
		return nil
	}
	switch c.name {
	case "help":
		m.page = pageHelp
	case "home":
		m.page = pageHome
	case "log":
		m.page = pageLog
		switch arg {
		case "errors":
			m.logView.setErrors(true)
		case "all":
			m.logView.setErrors(false)
		}
	case "open":
		return m.openPage()
	case "clear":
		m.clearLog()
	case "quit":
		return m.askQuit()
	}
	return nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
