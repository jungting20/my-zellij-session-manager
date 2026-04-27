package main

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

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
