package tui

import (
	"encoding/json"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	types "github.com/epicseven-cup/rakan/model"
)

type RequestFocus int

const (
	FocusMethod RequestFocus = iota
	FocusURL
	FocusHeaders
	FocusBody
)

type RequestMode int

const (
	ModeNormal RequestMode = iota
	ModeInsert
)

var httpMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

type ClipboardReadMsg struct{ Content string }

type RequestModel struct {
	methodIdx int
	urlInput  textinput.Model
	headersTA textarea.Model
	bodyTA    textarea.Model
	focus     RequestFocus
	mode      RequestMode
	pendingY  bool
	active    bool
	width     int
	height    int
}

func NewRequestModel() RequestModel {
	url := textinput.New()
	url.Placeholder = "https://..."
	url.Blur()

	headers := textarea.New()
	headers.Placeholder = "Authorization: Bearer {{TOKEN}}"
	headers.ShowLineNumbers = false
	headers.Blur()

	body := textarea.New()
	body.Placeholder = "(empty)"
	body.ShowLineNumbers = false
	body.Blur()

	return RequestModel{
		methodIdx: 0,
		urlInput:  url,
		headersTA: headers,
		bodyTA:    body,
		focus:     FocusURL,
		mode:      ModeNormal,
	}
}

func (m *RequestModel) SetSize(w, h int) {
	m.width = w
	m.height = h
	const MINSIZE = 4
	// labeledBox: border=2, padding=2 → contentW = w - 4
	contentW := max(MINSIZE, w-4)
	remaining := max(MINSIZE, h-6)
	halfH := max(MINSIZE, remaining/2)
	bodyH := max(MINSIZE, remaining-halfH)

	m.urlInput.Width = contentW
	m.headersTA.SetWidth(contentW)
	m.headersTA.SetHeight(halfH - 2)
	m.bodyTA.SetWidth(contentW)
	m.bodyTA.SetHeight(bodyH - 2)
}

func (m RequestModel) CurrentMethod() string {
	return httpMethods[m.methodIdx]
}

func (m RequestModel) ToClientRequest() types.Request {
	req := types.NewRequest()
	req.Method = types.HTTPMethod(httpMethods[m.methodIdx])
	req.URL = m.urlInput.Value()
	req.Body = m.bodyTA.Value()
	req.Headers = parseHeaders(m.headersTA.Value())
	return req
}

func (m *RequestModel) LoadRequest(r types.Request) {
	methodStr := string(r.Method)
	for i, method := range httpMethods {
		if method == methodStr {
			m.methodIdx = i
			break
		}
	}
	m.urlInput.SetValue(r.URL)
	m.bodyTA.SetValue(r.Body)

	var lines []string
	for k, vals := range r.Headers {
		for _, v := range vals {
			lines = append(lines, k+": "+v)
		}
	}
	m.headersTA.SetValue(strings.Join(lines, "\n"))
}

func (m *RequestModel) enterInsert() tea.Cmd {
	if m.focus == FocusMethod {
		return nil
	}
	m.urlInput.Blur()
	m.headersTA.Blur()
	m.bodyTA.Blur()
	m.mode = ModeInsert

	switch m.focus {
	case FocusURL:
		return m.urlInput.Focus()
	case FocusHeaders:
		return m.headersTA.Focus()
	case FocusBody:
		return m.bodyTA.Focus()
	}
	return nil
}

func (m *RequestModel) exitInsert() {
	m.urlInput.Blur()
	m.headersTA.Blur()
	m.bodyTA.Blur()
	m.mode = ModeNormal
}

func (m *RequestModel) jumpTo(f RequestFocus) tea.Cmd {
	if m.mode == ModeInsert {
		m.exitInsert()
	}
	m.focus = f
	return nil
}

func copyFieldCmd(content string) tea.Cmd {
	return func() tea.Msg {
		_ = clipboard.WriteAll(content)
		return nil
	}
}

func (m RequestModel) currentFieldValue() string {
	switch m.focus {
	case FocusMethod:
		return httpMethods[m.methodIdx]
	case FocusURL:
		return m.urlInput.Value()
	case FocusHeaders:
		return m.headersTA.Value()
	case FocusBody:
		return m.bodyTA.Value()
	}
	return ""
}

func pasteContentCmd(content string, focus RequestFocus) tea.Cmd {
	return func() tea.Msg {
		return ClipboardReadMsg{Content: content}
	}
}

func readClipboardCmd() tea.Cmd {
	return func() tea.Msg {
		content, _ := clipboard.ReadAll()
		return ClipboardReadMsg{Content: content}
	}
}

func (m RequestModel) Update(msg tea.Msg) (RequestModel, tea.Cmd) {
	switch msg := msg.(type) {
	case ClipboardReadMsg:
		switch m.focus {
		case FocusURL:
			m.urlInput.SetValue(m.urlInput.Value() + msg.Content)
		case FocusHeaders:
			m.headersTA.SetValue(m.headersTA.Value() + msg.Content)
		case FocusBody:
			content := msg.Content
			var v any
			if err := json.Unmarshal([]byte(content), &v); err == nil {
				if pretty, err := json.MarshalIndent(v, "", "  "); err == nil {
					content = string(pretty)
				}
			}
			m.bodyTA.SetValue(m.bodyTA.Value() + content)
		}
		return m, nil

	case tea.KeyMsg:
		// Bracketed paste (Cmd+V on macOS) — fires in any mode
		if msg.Paste {
			content := string(msg.Runes)
			var insertCmd tea.Cmd
			if m.focus != FocusMethod {
				insertCmd = m.enterInsert()
			}
			return m, tea.Batch(insertCmd, pasteContentCmd(content, m.focus))
		}

		if m.mode == ModeInsert {
			switch msg.String() {
			case "esc":
				m.exitInsert()
				return m, nil
			case "ctrl+v":
				return m, readClipboardCmd()
			}
			switch m.focus {
			case FocusURL:
				var cmd tea.Cmd
				m.urlInput, cmd = m.urlInput.Update(msg)
				return m, cmd
			case FocusHeaders:
				var cmd tea.Cmd
				m.headersTA, cmd = m.headersTA.Update(msg)
				return m, cmd
			case FocusBody:
				var cmd tea.Cmd
				m.bodyTA, cmd = m.bodyTA.Update(msg)
				return m, cmd
			}
			return m, nil
		}

		// Normal mode — yy or Y copies current field to clipboard
		if m.pendingY {
			m.pendingY = false
			if msg.String() == "y" {
				return m, copyFieldCmd(m.currentFieldValue())
			}
			return m, nil
		}

		switch msg.String() {
		case "i":
			cmd := m.enterInsert()
			return m, cmd
		case "Y":
			return m, copyFieldCmd(m.currentFieldValue())
		case "1":
			m.focus = FocusMethod
		case "2":
			m.focus = FocusURL
		case "3":
			m.focus = FocusHeaders
		case "4":
			m.focus = FocusBody
		case "y":
			m.pendingY = true
		case "p", "ctrl+v":
			// paste from clipboard; auto-enter insert on the target field
			var insertCmd tea.Cmd
			if m.focus != FocusMethod {
				insertCmd = m.enterInsert()
			}
			return m, tea.Batch(insertCmd, readClipboardCmd())
		case "tab":
			m.focus = (m.focus + 1) % 4
		case "shift+tab":
			m.focus = (m.focus + 3) % 4
		case "left", "[":
			if m.focus == FocusMethod {
				m.methodIdx = (m.methodIdx + len(httpMethods) - 1) % len(httpMethods)
			}
		case "right", "]":
			if m.focus == FocusMethod {
				m.methodIdx = (m.methodIdx + 1) % len(httpMethods)
			}
		case "ctrl+u":
			_ = clipboard.WriteAll(m.urlInput.Value())
		}
	}

	return m, nil
}

func (m RequestModel) View() string {
	w := m.width
	if w < 8 {
		return ""
	}

	hint := func(n, label string) string {
		return label + "  " + styleMuted.Render(n)
	}

	// Method box — auto height (1 content line → 3 total)
	methodLabel := hint("1", "Method")
	if !m.active {
		methodLabel += "  " + styleMuted.Render("^K")
	}
	methodBox := m.renderBox(methodLabel, m.renderMethods(), m.active && m.focus == FocusMethod, w, 0)

	// URL box — auto height
	urlLabel := hint("2", "URL")
	if m.active && m.focus == FocusURL && m.mode == ModeInsert {
		urlLabel = "URL  " + styleInsertBadge.Render("INSERT")
	}
	urlBox := m.renderBox(urlLabel, m.urlInput.View(), m.active && m.focus == FocusURL, w, 0)

	// Headers box — fixed height to fill the pane
	headersLabel := hint("3", "Headers")
	if m.active && m.focus == FocusHeaders && m.mode == ModeInsert {
		headersLabel = "Headers  " + styleInsertBadge.Render("INSERT")
	}
	remaining := m.height - 6 // subtract method(3) + url(3)
	if remaining < 4 {
		remaining = 4
	}
	halfH := remaining / 2
	if halfH < 4 {
		halfH = 4
	}
	headersBox := m.renderBox(headersLabel, m.headersTA.View(), m.active && m.focus == FocusHeaders, w, halfH)

	// Body box
	bodyLabel := hint("4", "Body")
	if m.active && m.focus == FocusBody && m.mode == ModeInsert {
		bodyLabel = "Body  " + styleInsertBadge.Render("INSERT")
	}
	bodyH := remaining - halfH
	if bodyH < 4 {
		bodyH = 4
	}
	bodyBox := m.renderBox(bodyLabel, m.bodyTA.View(), m.active && m.focus == FocusBody, w, bodyH)

	return lipgloss.JoinVertical(lipgloss.Left, methodBox, urlBox, headersBox, bodyBox)
}

func (m RequestModel) renderMethods() string {
	var parts []string
	for i, method := range httpMethods {
		if i == m.methodIdx {
			color := methodColors[method]
			parts = append(parts, lipgloss.NewStyle().
				Foreground(colorBg).
				Background(color).
				Bold(true).
				Padding(0, 1).
				Render(method))
		} else {
			parts = append(parts, styleMuted.Render(method))
		}
	}
	return strings.Join(parts, "  ")
}

func (m RequestModel) renderBox(label, content string, active bool, w, h int) string {
	return labeledBox(label, content, active, w, h)
}

func parseHeaders(s string) types.Headers {
	headers := make(types.Headers)
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		headers[key] = append(headers[key], val)
	}
	return headers
}
