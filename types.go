package main

import "github.com/charmbracelet/bubbles/textinput"

type session struct {
	name      string
	createdAt string
	exited    bool
	current   bool
}

type viewMode int

const (
	modeList viewMode = iota
	modeSearch
	modeRename
	modeNew
	modeConfirmKill
	modeConfirmDelete
	modeHelp
)

type (
	sessionsRefreshedMsg struct{ sessions []session }
	errMsg               struct{ err string }
)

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
