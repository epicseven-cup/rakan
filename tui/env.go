package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/google/uuid"
	types "github.com/epicseven-cup/rakan/model"
)

type EnvChangedMsg struct {
	EnvID uuid.UUID
}

type envItem struct {
	env      types.Environment
	isActive bool
}

func (e envItem) FilterValue() string { return e.env.Name }
func (e envItem) Title() string {
	if e.isActive {
		return lipgloss.NewStyle().Foreground(colorSuccess).Render("✓ ") + e.env.Name
	}
	return "  " + e.env.Name
}
func (e envItem) Description() string {
	return varsSummary(e.env.Variables)
}

type EnvModel struct {
	envs        []types.Environment
	activeEnvID uuid.UUID
	envList     list.Model
	editing     bool
	editTA      textarea.Model
	editIdx     int
	naming      bool
	nameInput   textinput.Model
	visible     bool
	width       int
	height      int
}

func NewEnvModel() EnvModel {
	l := newOverlayList("Environments")

	ta := textarea.New()
	ta.Placeholder = "KEY=VALUE\nANOTHER=VALUE"
	ta.ShowLineNumbers = false

	ni := textinput.New()
	ni.Placeholder = "Environment name"

	return EnvModel{
		envList:   l,
		editTA:    ta,
		nameInput: ni,
	}
}

func (m *EnvModel) SetEnvironments(envs []types.Environment, activeID uuid.UUID) {
	m.envs = envs
	m.activeEnvID = activeID
	m.rebuildList()
}

func (m *EnvModel) ActiveEnv() *types.Environment {
	for i := range m.envs {
		if m.envs[i].ID == m.activeEnvID {
			return &m.envs[i]
		}
	}
	return nil
}

func (m *EnvModel) Environments() []types.Environment {
	return m.envs
}

func (m *EnvModel) rebuildList() {
	items := make([]list.Item, len(m.envs))
	for i, e := range m.envs {
		items[i] = envItem{env: e, isActive: e.ID == m.activeEnvID}
	}
	m.envList.SetItems(items)
}

func (m *EnvModel) Show() {
	m.visible = true
	m.editing = false
	m.naming = false
	m.rebuildList()
}

func (m *EnvModel) Hide() {
	m.visible = false
}

func (m *EnvModel) SetSize(w, h int) {
	m.width = w
	m.height = h
	overlayW := min(w-8, 60)
	overlayH := min(h-6, 30)
	m.envList.SetSize(overlayW-4, overlayH-6)
	m.editTA.SetWidth(overlayW - 4)
	m.editTA.SetHeight(overlayH - 8)
}

func (m EnvModel) Update(msg tea.Msg) (EnvModel, tea.Cmd) {
	if !m.visible {
		return m, nil
	}

	if m.naming {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "esc":
				m.naming = false
				m.nameInput.Blur()
			case "enter":
				name := strings.TrimSpace(m.nameInput.Value())
				if name != "" {
					m.envs = append(m.envs, types.Environment{
						ID:        uuid.New(),
						Name:      name,
						Variables: make(map[string]string),
					})
					m.rebuildList()
				}
				m.naming = false
				m.nameInput.Blur()
			default:
				var cmd tea.Cmd
				m.nameInput, cmd = m.nameInput.Update(msg)
				return m, cmd
			}
		}
		return m, nil
	}

	if m.editing {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "ctrl+s":
				vars := parseEnvVars(m.editTA.Value())
				m.envs[m.editIdx].Variables = vars
				m.editing = false
				m.editTA.Blur()
				m.rebuildList()
			case "esc":
				m.editing = false
				m.editTA.Blur()
			default:
				var cmd tea.Cmd
				m.editTA, cmd = m.editTA.Update(msg)
				return m, cmd
			}
		}
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			m.visible = false
			return m, nil

		case "enter":
			item, ok := m.envList.SelectedItem().(envItem)
			if ok {
				m.activeEnvID = item.env.ID
				m.rebuildList()
				id := item.env.ID
				return m, func() tea.Msg {
					return EnvChangedMsg{EnvID: id}
				}
			}

		case "e":
			idx := m.envList.Index()
			if idx >= 0 && idx < len(m.envs) {
				m.editIdx = idx
				m.editing = true
				m.editTA.SetValue(formatEnvVars(m.envs[idx].Variables))
				return m, m.editTA.Focus()
			}

		case "n":
			m.naming = true
			m.nameInput.SetValue("")
			return m, m.nameInput.Focus()

		case "d":
			idx := m.envList.Index()
			if idx >= 0 && idx < len(m.envs) {
				if m.envs[idx].ID == m.activeEnvID {
					m.activeEnvID = uuid.Nil
				}
				m.envs = append(m.envs[:idx], m.envs[idx+1:]...)
				m.rebuildList()
			}
		}
	}

	var cmd tea.Cmd
	m.envList, cmd = m.envList.Update(msg)
	return m, cmd
}

func (m EnvModel) View() string {
	if !m.visible {
		return ""
	}

	overlayW := min(m.width-8, 60)
	overlayH := min(m.height-6, 30)

	var content string
	switch {
	case m.naming:
		content = lipgloss.JoinVertical(lipgloss.Left,
			styleTitle.Render("New Environment"),
			"",
			m.nameInput.View(),
			"",
			styleMuted.Render("Enter confirm  Esc cancel"),
		)
	case m.editing:
		name := ""
		if m.editIdx < len(m.envs) {
			name = m.envs[m.editIdx].Name
		}
		content = lipgloss.JoinVertical(lipgloss.Left,
			styleTitle.Render("Edit: "+name),
			styleMuted.Render("Format: KEY=VALUE"),
			"",
			m.editTA.View(),
			"",
			styleMuted.Render("Ctrl+S save  Esc cancel"),
		)
	default:
		hints := styleMuted.Render("Enter activate  e edit  n new  d delete  Esc close")
		content = lipgloss.JoinVertical(lipgloss.Left, m.envList.View(), hints)
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorderActive).
		Background(colorSurface).
		Padding(1, 2).
		Width(overlayW).
		Height(overlayH).
		Render(content)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func parseEnvVars(s string) map[string]string {
	vars := make(map[string]string)
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			vars[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	return vars
}

func formatEnvVars(vars map[string]string) string {
	var lines []string
	for k, v := range vars {
		lines = append(lines, k+"="+v)
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

func varsSummary(vars map[string]string) string {
	n := len(vars)
	if n == 0 {
		return "no variables"
	}
	return fmt.Sprintf("%d variable%s", n, func() string {
		if n == 1 {
			return ""
		}
		return "s"
	}())
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
