package main

import "github.com/charmbracelet/bubbles/textinput"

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
