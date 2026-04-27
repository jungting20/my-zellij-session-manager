# Zellij Session Manager 구현 계획

## 개요

Go + Bubble Tea 기반의 TUI Zellij 세션 매니저. 기존 `tview` 구현을 Bubble Tea로 전면 교체.

## 기술 스택

- Go 1.26
- TUI: `github.com/charmbracelet/bubbletea`
- 컴포넌트: `github.com/charmbracelet/bubbles` (list, textinput)
- 스타일링: `github.com/charmbracelet/lipgloss`
- Zellij 연동: `os/exec`로 `zellij` CLI 래핑

## 요구사항 매핑

| # | 요구사항 | 구현 방법 |
|---|---------|----------|
| 1 | 쓰기 편한 UX | Bubble Tea + bubbles/list (커서 이동, 하단 헬프바) |
| 2 | 세션 목록(이름+생성시간+EXITED) | `zellij ls` 출력 파싱 |
| 3 | Enter → attach | `zellij attach <name>` 실행 (TTY 양도) |
| 4 | 특정 키 → detach(=kill) | `d` 키 → `zellij kill-sessions <name>` |
| 5 | 특정 키 → rename | `r` 키 → 입력 모드 → `zellij action rename-session` |

## 추가 기능 (옵션 e: 전부 포함)

- `n`: 새 세션 생성 (이름 입력 후 `zellij -s <name>` attach)
- `x`: 영구 삭제 (`zellij delete-session <name>`)
- `K`: kill (detach와 동일; 명시적 alias)
- `/`: 필터 검색 (bubbles/list 내장)
- `R`: 목록 새로고침
- `q` / `Ctrl+C`: 종료
- `?`: 헬프 토글

## `zellij ls` 출력 파싱

예시 출력:
```
my-session [Created 2h 15m ago]
old-session [Created 1d ago] (EXITED - attach to resurrect)
```

파싱 규칙:
- 첫 토큰 = 세션 이름
- `[Created ... ago]` = 생성 시간
- `(EXITED ...)` 포함 여부 = exited 플래그

ANSI 컬러 제거 필요 (`--no-color` 플래그 없으면 regex로 스트립).

## 파일 구조

단일 파일 유지 (`main.go`) — 규모가 작으므로 분리하지 않음.

```
main.go
  ├── type session struct { name, createdAt string; exited bool }
  ├── type model struct { list, mode, input, err }
  ├── listSessions() ([]session, error)
  ├── parseSessions(raw string) []session
  ├── attachSession(name) tea.Cmd      // tea.ExecProcess
  ├── killSession(name) tea.Cmd
  ├── renameSession(old, new) tea.Cmd
  ├── deleteSession(name) tea.Cmd
  ├── newSession(name) tea.Cmd
  ├── model.Init/Update/View
  └── main()
```

## 상태 머신

```mermaid
stateDiagram-v2
    [*] --> listView
    listView --> listView: up/down/filter
    listView --> attached: Enter (tea.ExecProcess)
    attached --> listView: 세션 종료/detach 후 복귀
    listView --> renameMode: r
    renameMode --> listView: Enter/Esc
    listView --> newMode: n
    newMode --> attached: Enter
    listView --> confirmKill: d or K
    confirmKill --> listView: y/n
    listView --> confirmDelete: x
    confirmDelete --> listView: y/n
    listView --> [*]: q
```

## 키맵

| 키 | 동작 |
|----|------|
| `↑`/`↓`, `j`/`k` | 커서 이동 |
| `Enter` | attach |
| `d` / `K` | kill-session (확인 프롬프트) |
| `x` | delete-session (resurrectable 영구 삭제, 확인 프롬프트) |
| `r` | rename (입력창) |
| `n` | new session (입력창) |
| `R` | 목록 새로고침 |
| `/` | 필터 검색 |
| `?` | 헬프 토글 |
| `q`, `Ctrl+C` | 종료 |

## 핵심 구현 포인트

### 1. Attach 시 TTY 양도
Bubble Tea의 `tea.ExecProcess`로 `zellij attach <name>`을 실행 — 자식 프로세스에 TTY를 완전히 넘겼다가, 세션 detach/종료 시 TUI로 복귀하며 자동으로 목록 refresh.

### 2. 비동기 명령 실행
kill/rename/delete 등은 `tea.Cmd`로 감싸 비동기 실행 → 결과 메시지를 Update에 전달 → 에러 시 하단 status bar에 표시.

### 3. rename 주의점
`zellij action rename-session`은 **현재 attach된 세션**의 이름만 변경 가능.
→ 타겟 세션에 일시 attach하여 action 전송하는 방식 필요:
```
zellij -s <old> attach --index 0 action rename-session <new>
```
또는 `zellij --session <name> action rename-session <new>` (세션 지정 형태 테스트 필요).

**검증 필요 항목**: 외부에서 특정 세션 rename 가능한 최종 명령어 형태.
→ 먼저 `zellij --session <name> action rename-session <new>` 시도 후 실패 시 대안.

### 4. UI 레이아웃 (lipgloss)
```
┌─ Zellij Sessions ──────────────────────┐
│ > my-session   2h 15m ago              │
│   work         5m ago                  │
│   old          1d ago      [EXITED]    │
│                                        │
│ / filter                               │
└────────────────────────────────────────┘
 enter:attach  d:kill  r:rename  n:new  x:delete  R:refresh  q:quit
```

## 의존성 변경 (go.mod)

제거: `github.com/rivo/tview`
추가:
- `github.com/charmbracelet/bubbletea`
- `github.com/charmbracelet/bubbles`
- `github.com/charmbracelet/lipgloss`

## 구현 단계

1. 의존성 교체 (`go get` 추가, `go mod tidy`)
2. `main.go` 전면 재작성
   - 세션 파싱 로직
   - Bubble Tea 모델/Update/View
   - 각 액션에 대한 `tea.Cmd`
3. 빌드 검증 (`go build ./...`)
4. 수동 테스트
   - 목록 표시
   - attach → detach 복귀
   - kill/rename/delete/new 동작

## 제안하는 추가 고려사항

1. **설정 파일**: `~/.config/zellij-sm/config.toml` — 기본 레이아웃, 컬러 테마 등 (MVP에서는 제외)
2. **로그 레이아웃 적용**: 새 세션 생성 시 layout 선택 (향후 확장)
3. **빈 목록 처리**: 세션이 없을 때 "n 키로 새 세션 생성" 안내
4. **자동 새로고침**: 2초마다 `tea.Tick`으로 목록 갱신 (선택)
5. **exited 세션 강조**: 별도 색상 + 아이콘 표시
6. **확인 프롬프트**: kill/delete 시 실수 방지용 y/n 프롬프트
