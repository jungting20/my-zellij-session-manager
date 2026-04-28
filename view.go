package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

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
	sb.WriteString(m.titleView())
	sb.WriteString(m.sessionListView())
	sb.WriteString("\n")
	sb.WriteString(m.subModeView())

	return borderStyle.Render(sb.String())
}

func (m model) titleView() string {
	return titleStyle.Render("  Zellij Session Manager") + "\n\n"
}

func (m model) sessionListView() string {
	var sb strings.Builder

	filtered := m.filteredSessions()
	if len(m.sessions) == 0 {
		sb.WriteString(normalStyle.Render("  세션 없음. n 키로 새 세션을 만들어보세요."))
		sb.WriteString("\n")
		return sb.String()
	}
	if len(filtered) == 0 {
		sb.WriteString(normalStyle.Render("  검색 결과 없음."))
		sb.WriteString("\n")
		return sb.String()
	}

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

	return sb.String()
}

func (m model) subModeView() string {
	var sb strings.Builder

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
	case modeSearch:
		sb.WriteString(confirmStyle.Render("  / "))
		sb.WriteString(m.search.View())
		sb.WriteString("\n")
		sb.WriteString(helpStyle.Render("  enter:confirm  esc:cancel & clear"))
		sb.WriteString("\n")
	default:
		if m.search.Value() != "" {
			sb.WriteString(helpStyle.Render("  / "))
			sb.WriteString(m.search.View())
			sb.WriteString("\n")
		}
		if m.statusMsg != "" {
			sb.WriteString(statusStyle.Render("  ⚠ " + m.statusMsg))
			sb.WriteString("\n")
		} else {
			sb.WriteString(helpStyle.Render("  /:search  enter:switch  d:kill  x:delete  r:rename  n:new  R:refresh  ?:help  ^C:quit"))
			sb.WriteString("\n")
		}
	}

	return sb.String()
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
  /             검색 모드 진입 (Enter: 확정, Esc: 취소 및 초기화)
  ?             이 헬프 토글
  q / Ctrl+C    종료

  아무 키나 누르면 돌아갑니다.
`
	return borderStyle.Render(titleStyle.Render("  Help") + help)
}
