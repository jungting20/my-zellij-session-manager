package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ─── 데이터 타입 ──────────────────────────────────────────────────────────────

type session struct {
	name      string
	createdAt string
	exited    bool
	current   bool
}

type viewMode int

const (
	modeList viewMode = iota
	modeRename
	modeNew
	modeConfirmKill
	modeConfirmDelete
	modeHelp
)

// ─── 메시지 타입 ──────────────────────────────────────────────────────────────

type (
	sessionsRefreshedMsg struct{ sessions []session }
	errMsg               struct{ err string }
)

// ─── 모델 ─────────────────────────────────────────────────────────────────────

type model struct {
	sessions  []session
	cursor    int
	mode      viewMode
	input     textinput.Model
	search    textinput.Model
	statusMsg string
	width     int
	height    int
}

func newModel(sessions []session) model {
	ti := textinput.New()
	ti.CharLimit = 128

	si := textinput.New()
	si.Placeholder = "세션 검색..."
	si.CharLimit = 128
	si.Focus()

	return model{
		sessions: sessions,
		mode:     modeList,
		input:    ti,
		search:   si,
	}
}

func (m model) filteredSessions() []session {
	q := strings.TrimSpace(m.search.Value())
	if q == "" {
		return m.sessions
	}
	q = strings.ToLower(q)
	var result []session
	for _, s := range m.sessions {
		if strings.Contains(strings.ToLower(s.name), q) {
			result = append(result, s)
		}
	}
	return result
}

func (m model) selectedSession() (session, bool) {
	filtered := m.filteredSessions()
	if len(filtered) == 0 || m.cursor < 0 || m.cursor >= len(filtered) {
		return session{}, false
	}
	return filtered[m.cursor], true
}

// ─── ANSI 제거 ────────────────────────────────────────────────────────────────

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*m|\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiRe.ReplaceAllString(s, "")
}

// ─── 세션 파싱 ────────────────────────────────────────────────────────────────

var createdAtRe = regexp.MustCompile(`\[Created (.+?) ago\]`)

func parseSessions(raw string) []session {
	var result []session
	for _, line := range strings.Split(raw, "\n") {
		clean := strings.TrimSpace(stripANSI(line))
		if clean == "" {
			continue
		}

		// 이름은 첫 번째 공백 전까지
		parts := strings.SplitN(clean, " ", 2)
		name := parts[0]
		if name == "" {
			continue
		}

		rest := ""
		if len(parts) > 1 {
			rest = parts[1]
		}

		createdAt := ""
		if m := createdAtRe.FindStringSubmatch(rest); len(m) == 2 {
			createdAt = m[1]
		}

		exited := strings.Contains(rest, "EXITED")
		current := strings.Contains(rest, "(current)")

		result = append(result, session{
			name:      name,
			createdAt: createdAt,
			exited:    exited,
			current:   current,
		})
	}
	return result
}

// ─── 커맨드 ───────────────────────────────────────────────────────────────────

func fetchSessions() tea.Msg {
	out, err := exec.Command("zellij", "ls").Output()
	if err != nil {
		return errMsg{err: err.Error()}
	}
	return sessionsRefreshedMsg{sessions: parseSessions(string(out))}
}

func killSession(name string) tea.Cmd {
	return func() tea.Msg {
		err := exec.Command("zellij", "kill-sessions", name).Run()
		if err != nil {
			return errMsg{err: fmt.Sprintf("kill-sessions: %s", err)}
		}
		return fetchSessions()
	}
}

func deleteSession(name string) tea.Cmd {
	return func() tea.Msg {
		err := exec.Command("zellij", "delete-session", name).Run()
		if err != nil {
			return errMsg{err: fmt.Sprintf("delete-session: %s", err)}
		}
		return fetchSessions()
	}
}

func renameSession(newName string) tea.Cmd {
	return func() tea.Msg {
		err := exec.Command("zellij", "action", "rename-session", newName).Run()
		if err != nil {
			return errMsg{err: fmt.Sprintf("rename-session: %s", err)}
		}
		return fetchSessions()
	}
}

func newSession(name string) tea.Cmd {
	return tea.ExecProcess(
		exec.Command("zellij", "--session", name),
		func(err error) tea.Msg {
			if err != nil {
				return errMsg{err: fmt.Sprintf("new session: %s", err)}
			}
			return fetchSessions()
		},
	)
}

func switchSession(name string) tea.Cmd {
	return func() tea.Msg {
		err := exec.Command("zellij", "action", "switch-session", name).Run()
		if err != nil {
			return errMsg{err: fmt.Sprintf("switch-session: %s", err)}
		}
		return tea.QuitMsg{}
	}
}

// ─── Bubble Tea 인터페이스 ────────────────────────────────────────────────────

func (m model) Init() tea.Cmd {
	return fetchSessions
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case sessionsRefreshedMsg:
		m.sessions = msg.sessions
		filtered := m.filteredSessions()
		if m.cursor >= len(filtered) && len(filtered) > 0 {
			m.cursor = len(filtered) - 1
		}
		m.statusMsg = ""
		return m, nil

	case errMsg:
		m.statusMsg = msg.err
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	// textinput 위임 (KeyMsg가 아닌 경우만 - blink 등 내부 메시지)
	if m.mode == modeRename || m.mode == modeNew {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	if m.mode == modeList {
		var cmd tea.Cmd
		m.search, cmd = m.search.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// 입력 모드 (rename / new)
	if m.mode == modeRename || m.mode == modeNew {
		switch msg.Type {
		case tea.KeyEsc:
			m.mode = modeList
			m.input.SetValue("")
			m.input.Blur()
			m.search.Focus()
			return m, nil
		case tea.KeyEnter:
			val := strings.TrimSpace(m.input.Value())
			prevMode := m.mode
			m.input.SetValue("")
			m.input.Blur()
			m.mode = modeList
			m.search.Focus()
			if val == "" {
				return m, nil
			}
			if prevMode == modeNew {
				return m, newSession(val)
			}
			return m, renameSession(val)
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	// 확인 프롬프트 모드
	if m.mode == modeConfirmKill || m.mode == modeConfirmDelete {
		switch {
		case msg.Type == tea.KeyEsc || (msg.Type == tea.KeyRunes && string(msg.Runes) == "n"):
			m.mode = modeList
			m.search.Focus()
			return m, nil
		case msg.Type == tea.KeyRunes && string(msg.Runes) == "y":
			s, ok := m.selectedSession()
			if !ok {
				m.mode = modeList
				m.search.Focus()
				return m, nil
			}
			prevMode := m.mode
			m.mode = modeList
			m.search.Focus()
			if prevMode == modeConfirmKill {
				return m, killSession(s.name)
			}
			return m, deleteSession(s.name)
		}
		return m, nil
	}

	// 헬프 모드
	if m.mode == modeHelp {
		m.mode = modeList
		m.search.Focus()
		return m, nil
	}

	// 리스트 모드
	filtered := m.filteredSessions()

	switch {
	case msg.Type == tea.KeyCtrlC:
		return m, tea.Quit

	case msg.Type == tea.KeyUp || (msg.Type == tea.KeyRunes && string(msg.Runes) == "k"):
		if m.cursor > 0 {
			m.cursor--
		}

	case msg.Type == tea.KeyDown || (msg.Type == tea.KeyRunes && string(msg.Runes) == "j"):
		if m.cursor < len(filtered)-1 {
			m.cursor++
		}

	case msg.Type == tea.KeyEnter:
		if s, ok := m.selectedSession(); ok {
			return m, switchSession(s.name)
		}

	case msg.Type == tea.KeyEsc:
		// 검색어 초기화
		m.search.SetValue("")
		m.cursor = 0

	case msg.Type == tea.KeyRunes && string(msg.Runes) == "r":
		if s, ok := m.selectedSession(); ok {
			m.mode = modeRename
			m.search.Blur()
			m.input.SetValue(s.name)
			m.input.Focus()
			m.input.CursorEnd()
		}

	case msg.Type == tea.KeyRunes && string(msg.Runes) == "n":
		m.mode = modeNew
		m.search.Blur()
		m.input.SetValue("")
		m.input.Focus()

	case msg.Type == tea.KeyRunes && string(msg.Runes) == "d":
		if _, ok := m.selectedSession(); ok {
			m.mode = modeConfirmKill
		}

	case msg.Type == tea.KeyRunes && string(msg.Runes) == "x":
		if _, ok := m.selectedSession(); ok {
			m.mode = modeConfirmDelete
		}

	case msg.Type == tea.KeyRunes && string(msg.Runes) == "R":
		return m, fetchSessions

	case msg.Type == tea.KeyRunes && string(msg.Runes) == "?":
		m.mode = modeHelp

	default:
		// 나머지 입력은 검색창으로 전달
		var cmd tea.Cmd
		m.search, cmd = m.search.Update(msg)
		// 검색어 변경 시 cursor 초기화
		m.cursor = 0
		return m, cmd
	}

	return m, nil
}

// ─── 스타일 ───────────────────────────────────────────────────────────────────

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("99")).Padding(0, 1)
	cursorStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	normalStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	exitedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Strikethrough(true)
	currentStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("82")).Bold(true)
	helpStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	statusStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	confirmStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))
	borderStyle  = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("99")).
			Padding(0, 1)
)

func (m model) View() string {
	switch m.mode {
	case modeHelp:
		return m.helpView()
	}

	var sb strings.Builder

	// 타이틀
	sb.WriteString(titleStyle.Render("  Zellij Session Manager"))
	sb.WriteString("\n\n")

	// 세션 목록 (필터 적용)
	filtered := m.filteredSessions()
	if len(m.sessions) == 0 {
		sb.WriteString(normalStyle.Render("  세션 없음. n 키로 새 세션을 만들어보세요."))
		sb.WriteString("\n")
	} else if len(filtered) == 0 {
		sb.WriteString(normalStyle.Render("  검색 결과 없음."))
		sb.WriteString("\n")
	} else {
		for i, s := range filtered {
			cursor := "  "
			if i == m.cursor {
				cursor = cursorStyle.Render("> ")
			}

			label := s.name
			created := ""
			if s.createdAt != "" {
				created = fmt.Sprintf("  %s ago", s.createdAt)
			}

			var row string
			switch {
			case s.exited:
				row = exitedStyle.Render(fmt.Sprintf("%-30s%-20s [EXITED]", label, created))
			case s.current:
				row = currentStyle.Render(fmt.Sprintf("%-30s%-20s (current)", label, created))
			default:
				row = normalStyle.Render(fmt.Sprintf("%-30s%s", label, created))
			}

			sb.WriteString(cursor + row + "\n")
		}
	}

	sb.WriteString("\n")

	// 서브 모드 UI
	switch m.mode {
	case modeRename:
		sb.WriteString(confirmStyle.Render("  Rename: "))
		sb.WriteString(m.input.View())
		sb.WriteString("\n")
	case modeNew:
		sb.WriteString(confirmStyle.Render("  New session name: "))
		sb.WriteString(m.input.View())
		sb.WriteString("\n")
	case modeConfirmKill:
		if s, ok := m.selectedSession(); ok {
			sb.WriteString(confirmStyle.Render(fmt.Sprintf("  Kill session '%s'? [y/n]", s.name)))
			sb.WriteString("\n")
		}
	case modeConfirmDelete:
		if s, ok := m.selectedSession(); ok {
			sb.WriteString(confirmStyle.Render(fmt.Sprintf("  Permanently delete '%s'? [y/n]", s.name)))
			sb.WriteString("\n")
		}
	default:
		// 검색창
		sb.WriteString(helpStyle.Render("  / "))
		sb.WriteString(m.search.View())
		sb.WriteString("\n")
		// 상태 메시지 또는 힌트
		if m.statusMsg != "" {
			sb.WriteString(statusStyle.Render("  ⚠ " + m.statusMsg))
			sb.WriteString("\n")
		} else {
			sb.WriteString(helpStyle.Render("  enter:switch  d:kill  x:delete  r:rename  n:new  R:refresh  esc:clear  ?:help  ^C:quit"))
			sb.WriteString("\n")
		}
	}

	return borderStyle.Render(sb.String())
}

func (m model) helpView() string {
	help := `
  Zellij Session Manager - 키 바인딩

  ↑/↓ or j/k   커서 이동
  Enter         선택한 세션으로 switch
  d             세션 kill (확인 프롬프트)
  x             세션 영구 삭제 (resurrectable 세션)
  r             세션 이름 변경
  n             새 세션 생성
  R             목록 새로고침
  /             (bubbles 내장 필터 - 추후 지원)
  ?             이 헬프 토글
  q / Ctrl+C    종료

  아무 키나 누르면 돌아갑니다.
`
	return borderStyle.Render(titleStyle.Render("  Help") + help)
}

// ─── 진입점 ───────────────────────────────────────────────────────────────────

func main() {
	p := tea.NewProgram(newModel(nil), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
