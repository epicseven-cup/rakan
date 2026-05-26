package tui

import (
	"encoding/json"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/google/uuid"
	"github.com/epicseven-cup/rakan/client"
	types "github.com/epicseven-cup/rakan/model"
	"github.com/epicseven-cup/rakan/store"
)

type Pane int

const (
	PaneHistory Pane = iota
	PaneRequest
	PaneResponse
)

type ResponseReadyMsg struct {
	Response types.Response
	Request  types.Request
}

type AppModel struct {
	history      HistoryModel
	request      RequestModel
	response     ResponseModel
	collections  CollectionsModel
	env          EnvModel
	focus  Pane
	width  int
	height       int
	quitting     bool
}

func New(opts types.StartupOpts) (AppModel, error) {
	m := AppModel{
		history:     NewHistoryModel(),
		request:     NewRequestModel(),
		response:    NewResponseModel(),
		collections: NewCollectionsModel(),
		env:         NewEnvModel(),
		focus:       PaneRequest,
	}

	// Load persisted state
	if history, err := store.LoadHistory(); err == nil && history != nil {
		m.history.SetEntries(history)
	}

	cols, _ := store.LoadCollections()
	if cols == nil {
		cols = []types.Collection{}
	}
	m.collections.SetCollections(cols)

	envs, _ := store.LoadEnvironments()
	if envs == nil {
		envs = []types.Environment{}
	}

	cfg, _ := store.LoadConfig()
	m.env.SetEnvironments(envs, cfg.ActiveEnvID)

	// Apply startup opts
	if opts.URL != "" {
		m.request.urlInput.SetValue(opts.URL)
		m.request.focus = FocusURL
	}
	if opts.Body != "" {
		body := opts.Body
		var v any
		if err := json.Unmarshal([]byte(body), &v); err == nil {
			if pretty, err := json.MarshalIndent(v, "", "  "); err == nil {
				body = string(pretty)
			}
		}
		m.request.bodyTA.SetValue(body)
		if opts.URL == "" {
			m.request.focus = FocusBody
		}
	}
	if opts.Method != "" {
		method := string(opts.Method)
		for i, m2 := range httpMethods {
			if m2 == method {
				m.request.methodIdx = i
				break
			}
		}
	}

	return m, nil
}

func (m AppModel) Init() tea.Cmd {
	return tea.Batch(
		tea.SetWindowTitle("rakan"),
		func() tea.Msg { return tea.EnableBracketedPaste() },
	)
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Overlay handling: route to collections/env first when visible
	if m.collections.visible {
		var cmd tea.Cmd
		m.collections, cmd = m.collections.Update(msg)
		if !m.collections.visible {
			_ = store.SaveCollections(m.collections.collections)
		}
		return m, cmd
	}

	if m.env.visible {
		var cmd tea.Cmd
		m.env, cmd = m.env.Update(msg)
		if !m.env.visible {
			_ = store.SaveEnvironments(m.env.Environments())
		}
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateSizes()
		return m, nil

	case ResponseReadyMsg:
		resp := msg.Response
		req := msg.Request
		m.response.SetResponse(&resp, &req)
		if len(m.history.entries) > 0 {
			m.history.entries[0].Response = resp
			m.history.rebuildItems()
		}
		_ = store.SaveHistory(m.history.entries)
		return m, nil

	case SpinnerTickMsg:
		var cmd tea.Cmd
		m.response, cmd = m.response.Update(msg)
		return m, cmd

	case RequestSelectedMsg:
		m.request.LoadRequest(msg.Request)
		m.focus = PaneRequest
		return m, nil

	case EnvChangedMsg:
		m.env.activeEnvID = msg.EnvID
		cfg, _ := store.LoadConfig()
		cfg.ActiveEnvID = msg.EnvID
		_ = store.SaveConfig(cfg)
		_ = store.SaveEnvironments(m.env.Environments())
		return m, nil

	case ClipboardReadMsg:
		var cmd tea.Cmd
		m.request, cmd = m.request.Update(msg)
		return m, cmd

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m AppModel) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	histW := m.historyWidth()
	reqH := m.requestHeight()
	// row 0 is the title bar
	contentY := msg.Y - 1

	// Scroll wheel: pass to whichever pane the cursor is over
	if msg.Action == tea.MouseActionPress && (msg.Button == tea.MouseButtonWheelUp || msg.Button == tea.MouseButtonWheelDown) {
		if msg.X < histW {
			var cmd tea.Cmd
			m.history, cmd = m.history.Update(msg)
			return m, cmd
		}
		if contentY >= reqH {
			var cmd tea.Cmd
			m.response, cmd = m.response.Update(msg)
			return m, cmd
		}
		return m, nil
	}

	// Left click: switch focus and optionally focus a request field
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
		if msg.X < histW {
			m.focus = PaneHistory
			var cmd tea.Cmd
			m.history, cmd = m.history.Update(msg)
			return m, cmd
		}
		if contentY < reqH {
			m.focus = PaneRequest
			// Map Y within request pane to a field (method=rows 0-2, url=3-5, headers/body split below)
			relY := contentY
			switch {
			case relY < 3:
				m.request.focus = FocusMethod
			case relY < 6:
				m.request.focus = FocusURL
			case relY < 6+reqH/2:
				m.request.focus = FocusHeaders
			default:
				m.request.focus = FocusBody
			}
			return m, nil
		}
		m.focus = PaneResponse
		return m, nil
	}

	return m, nil
}

func (m AppModel) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Global quit
	if msg.String() == "ctrl+q" {
		m.quitting = true
		return m, tea.Quit
	}

	// Pane navigation — works from any pane, any mode
	switch msg.String() {
	case "ctrl+h":
		m.focus = PaneHistory
		return m, nil
	case "ctrl+j":
		m.focus = PaneResponse
		return m, nil
	case "ctrl+k":
		m.focus = PaneRequest
		return m, nil
	}

	switch msg.String() {
	case "ctrl+o":
		if m.collections.visible {
			m.collections.Hide()
		} else {
			m.collections.Show()
		}
		return m, nil

	case "ctrl+e":
		if m.env.visible {
			m.env.Hide()
		} else {
			m.env.Show()
		}
		return m, nil

	case "ctrl+n":
		m.request = NewRequestModel()
		m.request.SetSize(m.requestWidth(), m.requestHeight())
		m.focus = PaneRequest
		return m, nil

	case "enter":
		if m.focus == PaneRequest && m.request.mode == ModeNormal {
			return m, m.sendRequest()
		}
	}

	switch m.focus {
	case PaneHistory:
		if msg.String() == "enter" {
			if entry := m.history.Selected(); entry != nil {
				m.request.LoadRequest(entry.Request)
				m.focus = PaneRequest
				return m, m.sendRequest()
			}
		}
		var cmd tea.Cmd
		m.history, cmd = m.history.Update(msg)
		return m, cmd

	case PaneRequest:
		var cmd tea.Cmd
		m.request, cmd = m.request.Update(msg)
		return m, cmd

	case PaneResponse:
		var cmd tea.Cmd
		m.response, cmd = m.response.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m *AppModel) sendRequest() tea.Cmd {
	req := m.request.ToClientRequest()
	if req.URL == "" {
		return nil
	}

	entry := types.HistoryEntry{
		Request:   req,
		Timestamp: time.Now(),
	}
	m.history.Prepend(entry)
	m.response.SetLoading(true)

	var envVars map[string]string
	if activeEnv := m.env.ActiveEnv(); activeEnv != nil {
		envVars = activeEnv.Variables
	}

	return tea.Batch(
		executeCmd(req, envVars),
		TickSpinnerCmd(),
	)
}

func executeCmd(req types.Request, envVars map[string]string) tea.Cmd {
	return func() tea.Msg {
		resp := client.Execute(req, envVars)
		return ResponseReadyMsg{Response: resp, Request: req}
	}
}

func (m AppModel) View() string {
	if m.quitting {
		return ""
	}
	if m.width == 0 {
		return "Loading…"
	}

	header := styleTitleBar.Width(m.width).Render("rakan")

	histW := m.historyWidth()
	contentH := m.contentHeight()

	// Set active state on sub-models for border highlighting
	m.history.active = (m.focus == PaneHistory)
	m.request.active = (m.focus == PaneRequest)
	m.response.active = (m.focus == PaneResponse)

	histView := panelBorderStyle(m.focus == PaneHistory).
		Width(histW - 2).
		Height(contentH - 2).
		Render(m.history.View())

	reqView := m.request.View()
	respView := m.response.View()
	rightPane := lipgloss.JoinVertical(lipgloss.Left, reqView, respView)

	mainArea := lipgloss.JoinHorizontal(lipgloss.Top, histView, rightPane)

	statusBar := m.renderStatusBar()

	base := lipgloss.JoinVertical(lipgloss.Left, header, mainArea, statusBar)

	if m.collections.visible {
		return m.collections.View()
	}
	if m.env.visible {
		return m.env.View()
	}

	return base
}

func (m AppModel) renderStatusBar() string {
	var modeBadge string
	if m.request.mode == ModeInsert {
		modeBadge = styleInsertBadge.Render("INSERT")
	} else {
		modeBadge = styleNormalBadge.Render("NORMAL")
	}

	var envName string
	if active := m.env.ActiveEnv(); active != nil {
		envName = styleKey.Render("env: ") + active.Name
	} else {
		envName = styleMuted.Render("env: none")
	}

	paneNames := map[Pane]string{
		PaneHistory:  "history",
		PaneRequest:  "request",
		PaneResponse: "response",
	}

	paneStr := styleKey.Render("pane: ") + paneNames[m.focus]

	hints := styleMuted.Render("^H hist  ^J resp  ^K req  ^O collections  ^E envs  Enter send  ^Q quit")

	parts := []string{modeBadge, envName, paneStr, hints}
	bar := strings.Join(parts, styleMuted.Render("  │  "))

	return styleStatusBar.Width(m.width).Render(bar)
}

func (m *AppModel) updateSizes() {
	histW := m.historyWidth()
	contentH := m.contentHeight()
	reqH := m.requestHeight()
	respH := m.responseHeight()

	m.history.SetSize(histW-2, contentH-2) // -2 each side for border
	m.request.SetSize(m.width-histW, reqH)
	m.response.SetSize(m.width-histW, respH)
	m.collections.SetSize(m.width, m.height)
	m.env.SetSize(m.width, m.height)
}

func (m AppModel) historyWidth() int {
	w := m.width * 25 / 100
	if w < 20 {
		w = 20
	}
	return w
}

func (m AppModel) contentHeight() int {
	h := m.height - 2 // header + status bar
	if h < 4 {
		h = 4
	}
	return h
}

func (m AppModel) requestWidth() int {
	return m.width - m.historyWidth()
}

func (m AppModel) requestHeight() int {
	h := m.contentHeight() / 2
	if h < 4 {
		h = 4
	}
	return h
}

func (m AppModel) responseHeight() int {
	return m.contentHeight() - m.requestHeight()
}

// envVarsFor returns vars map or nil for the active env.
func envVarsFor(env *types.Environment) map[string]string {
	if env == nil {
		return nil
	}
	return env.Variables
}

var _ = uuid.Nil // ensure uuid is used
