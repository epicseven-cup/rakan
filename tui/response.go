package tui

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	types "github.com/epicseven-cup/rakan/model"
)

type ResponseTab int

const (
	TabBody ResponseTab = iota
	TabHeaders
	TabInfo
)

type SpinnerTickMsg struct{}

type copyMenuItem struct {
	label    string
	getValue func() string
}

type CopyMenuModel struct {
	items   []copyMenuItem
	cursor  int
	visible bool
}

type ResponseModel struct {
	response    *types.Response
	lastRequest *types.Request
	vp          viewport.Model
	tab         ResponseTab
	loading     bool
	spinFrame   int
	spinFrames  []string
	copyMenu    CopyMenuModel
	active      bool
	width       int
	height      int
}

func NewResponseModel() ResponseModel {
	return ResponseModel{
		vp:         viewport.New(80, 20),
		spinFrames: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
	}
}

func (m *ResponseModel) SetSize(w, h int) {
	m.width = w
	m.height = h
	// header (tabs+status) = 3 lines, border = 2
	vpH := h - 5
	if vpH < 1 {
		vpH = 1
	}
	m.vp.Width = w - 4
	m.vp.Height = vpH
}

func (m *ResponseModel) SetLoading(loading bool) {
	m.loading = loading
	if loading {
		m.response = nil
	}
}

func (m *ResponseModel) SetResponse(resp *types.Response, req *types.Request) {
	m.response = resp
	m.lastRequest = req
	m.loading = false
	m.tab = TabBody
	m.buildCopyMenu()
	m.renderViewport()
}

func (m *ResponseModel) buildCopyMenu() {
	resp := m.response
	req := m.lastRequest
	m.copyMenu = CopyMenuModel{
		items: []copyMenuItem{
			{
				label: "Response body",
				getValue: func() string {
					if resp == nil {
						return ""
					}
					return resp.Body
				},
			},
			{
				label: "Response body (pretty)",
				getValue: func() string {
					if resp == nil {
						return ""
					}
					return prettyJSON(resp.Body)
				},
			},
			{
				label: "Response headers",
				getValue: func() string {
					if resp == nil {
						return ""
					}
					return formatHeadersText(resp.Headers)
				},
			},
			{
				label: "Request URL",
				getValue: func() string {
					if req == nil {
						return ""
					}
					return req.URL
				},
			},
			{
				label: "Copy as curl",
				getValue: func() string {
					if req == nil {
						return ""
					}
					return formatAsCurl(req)
				},
			},
		},
	}
}

func (m *ResponseModel) renderViewport() {
	if m.response == nil {
		m.vp.SetContent("")
		return
	}
	var content string
	switch m.tab {
	case TabBody:
		content = m.formatBody()
	case TabHeaders:
		content = formatHeadersColored(m.response.Headers)
	case TabInfo:
		content = m.formatInfo()
	}
	m.vp.SetContent(content)
	m.vp.GotoTop()
}

func TickSpinnerCmd() tea.Cmd {
	return tea.Tick(80*time.Millisecond, func(time.Time) tea.Msg {
		return SpinnerTickMsg{}
	})
}

func (m ResponseModel) Update(msg tea.Msg) (ResponseModel, tea.Cmd) {
	if m.copyMenu.visible {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "esc":
				m.copyMenu.visible = false
			case "up", "k":
				if m.copyMenu.cursor > 0 {
					m.copyMenu.cursor--
				}
			case "down", "j":
				if m.copyMenu.cursor < len(m.copyMenu.items)-1 {
					m.copyMenu.cursor++
				}
			case "enter":
				item := m.copyMenu.items[m.copyMenu.cursor]
				_ = clipboard.WriteAll(item.getValue())
				m.copyMenu.visible = false
			}
		}
		return m, nil
	}

	switch msg := msg.(type) {
	case SpinnerTickMsg:
		if m.loading {
			m.spinFrame = (m.spinFrame + 1) % len(m.spinFrames)
			return m, TickSpinnerCmd()
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "1":
			m.tab = TabBody
			m.renderViewport()
		case "2":
			m.tab = TabHeaders
			m.renderViewport()
		case "3":
			m.tab = TabInfo
			m.renderViewport()
		case "ctrl+c":
			if m.response != nil {
				_ = clipboard.WriteAll(m.response.Body)
			}
		case "ctrl+y":
			if m.response != nil {
				m.copyMenu.visible = true
				m.copyMenu.cursor = 0
			}
		default:
			var cmd tea.Cmd
			m.vp, cmd = m.vp.Update(msg)
			return m, cmd
		}
	}

	return m, nil
}

func (m ResponseModel) View() string {
	w := m.width
	if w < 8 {
		return ""
	}

	base := m.renderBase()

	if m.copyMenu.visible {
		overlay := m.renderCopyMenu()
		return lipgloss.Place(w, m.height, lipgloss.Center, lipgloss.Center, overlay)
	}
	return base
}

func (m ResponseModel) renderBase() string {
	w := m.width

	// Tab bar
	tabs := []string{
		tabStyle(1, "Body", m.tab == TabBody),
		tabStyle(2, "Headers", m.tab == TabHeaders),
		tabStyle(3, "Info", m.tab == TabInfo),
	}
	tabBar := strings.Join(tabs, " ")
	if !m.active {
		tabBar += "  " + styleMuted.Render("^J")
	}

	// Status row
	var statusRow string
	if m.loading {
		frame := m.spinFrames[m.spinFrame]
		statusRow = lipgloss.NewStyle().Foreground(colorAccent).Render(frame + " sending…")
	} else if m.response == nil {
		statusRow = styleMuted.Render("No response yet")
	} else if m.response.Error != "" {
		statusRow = styleError.Render("Error: " + m.response.Error)
	} else {
		statusRow = strings.Join([]string{
			StatusBadge(m.response.StatusCode),
			styleMuted.Render("•"),
			styleBase.Render(fmt.Sprintf("%dms", m.response.Duration.Milliseconds())),
			styleMuted.Render("•"),
			styleBase.Render(fmt.Sprintf("%s", humanSize(m.response.Size))),
			styleMuted.Render("•"),
			styleBase.Render(m.response.Version),
		}, " ")
	}

	divider := styleMuted.Render(strings.Repeat("─", w-4))

	var body string
	if m.loading {
		body = ""
	} else if m.response == nil {
		body = styleMuted.Render("  Press Enter to send a request")
	} else if m.response.Error != "" {
		body = styleError.Render(m.response.Error)
	} else {
		body = m.vp.View()
	}

	inner := lipgloss.JoinVertical(lipgloss.Left,
		tabBar,
		statusRow,
		divider,
		body,
	)

	return panelBorderStyle(m.active).Width(w - 2).Render(inner)
}

func (m ResponseModel) renderCopyMenu() string {
	var lines []string
	titleLine := styleTitle.Render("Copy")
	lines = append(lines, titleLine)
	lines = append(lines, "")
	for i, item := range m.copyMenu.items {
		prefix := "  "
		if i == m.copyMenu.cursor {
			prefix = lipgloss.NewStyle().Foreground(colorAccent).Render("> ")
		}
		lines = append(lines, prefix+item.label)
	}
	lines = append(lines, "")
	lines = append(lines, styleMuted.Render("Enter confirm  Esc cancel"))

	content := strings.Join(lines, "\n")
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorderActive).
		Background(colorSurface).
		Padding(1, 2).
		Width(40).
		Render(content)
}

func tabStyle(n int, label string, active bool) string {
	s := fmt.Sprintf("[%d %s]", n, label)
	if active {
		return styleTabActive.Render(s)
	}
	return styleTab.Render(s)
}

func (m ResponseModel) formatBody() string {
	if m.response == nil {
		return ""
	}
	if m.response.Error != "" {
		return styleError.Render(m.response.Error)
	}
	return prettyJSON(m.response.Body)
}

func (m ResponseModel) formatInfo() string {
	if m.response == nil {
		return ""
	}
	lines := []string{
		styleKey.Render("Status:   ") + m.response.Status,
		styleKey.Render("Duration: ") + fmt.Sprintf("%dms", m.response.Duration.Milliseconds()),
		styleKey.Render("Size:     ") + humanSize(m.response.Size),
		styleKey.Render("Protocol: ") + m.response.Version,
	}
	if m.lastRequest != nil {
		lines = append(lines, "")
		lines = append(lines, styleKey.Render("Method:   ")+string(m.lastRequest.Method))
		lines = append(lines, styleKey.Render("URL:      ")+m.lastRequest.URL)
	}
	return strings.Join(lines, "\n")
}

func formatAsCurl(req *types.Request) string {
	var sb strings.Builder
	sb.WriteString("curl -X " + string(req.Method))
	for k, vals := range req.Headers {
		for _, v := range vals {
			sb.WriteString(fmt.Sprintf(" \\\n  -H '%s: %s'", k, v))
		}
	}
	if req.Body != "" {
		sb.WriteString(fmt.Sprintf(" \\\n  -d '%s'", strings.ReplaceAll(req.Body, "'", "'\\''")))
	}
	sb.WriteString(fmt.Sprintf(" \\\n  '%s'", req.URL))
	return sb.String()
}

func formatHeadersText(headers types.Headers) string {
	var lines []string
	for k, vals := range headers {
		for _, v := range vals {
			lines = append(lines, k+": "+v)
		}
	}
	return strings.Join(lines, "\n")
}

func formatHeadersColored(headers types.Headers) string {
	var lines []string
	for k, vals := range headers {
		for _, v := range vals {
			lines = append(lines, styleKey.Render(k+": ")+v)
		}
	}
	if len(lines) == 0 {
		return styleMuted.Render("(no headers)")
	}
	return strings.Join(lines, "\n")
}

func prettyJSON(s string) string {
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return s
	}
	pretty, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return s
	}
	return colorizeJSON(string(pretty))
}

func colorizeJSON(s string) string {
	var sb strings.Builder
	lines := strings.Split(s, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]

		if strings.HasPrefix(trimmed, "\"") && strings.Contains(trimmed, "\":") {
			// Key: Value line
			colonIdx := strings.Index(trimmed, "\":")
			if colonIdx >= 0 {
				key := trimmed[:colonIdx+1]
				rest := trimmed[colonIdx+1:]
				sb.WriteString(indent +
					lipgloss.NewStyle().Foreground(colorCyan).Render(key) +
					":" + colorizeJSONValue(rest))
			} else {
				sb.WriteString(line)
			}
		} else {
			sb.WriteString(indent + colorizeJSONValue(trimmed))
		}
		sb.WriteString("\n")
	}
	return strings.TrimRight(sb.String(), "\n")
}

func colorizeJSONValue(s string) string {
	s = strings.TrimSpace(s)
	switch {
	case s == "true" || s == "false":
		return lipgloss.NewStyle().Foreground(colorPurple).Render(s)
	case s == "null":
		return styleMuted.Render(s)
	case strings.HasPrefix(s, "\""):
		return lipgloss.NewStyle().Foreground(colorSuccess).Render(s)
	case len(s) > 0 && (s[0] == '-' || (s[0] >= '0' && s[0] <= '9')):
		// number (may have trailing comma/bracket)
		numEnd := strings.IndexAny(s, ",]}")
		if numEnd < 0 {
			return lipgloss.NewStyle().Foreground(colorWarning).Render(s)
		}
		return lipgloss.NewStyle().Foreground(colorWarning).Render(s[:numEnd]) + s[numEnd:]
	default:
		return s
	}
}

func humanSize(b uint) string {
	if b < 1024 {
		return fmt.Sprintf("%d B", b)
	}
	if b < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(b)/1024)
	}
	return fmt.Sprintf("%.1f MB", float64(b)/1024/1024)
}
