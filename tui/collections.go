package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	types "github.com/epicseven-cup/rakan/model"
)

type RequestSelectedMsg struct {
	Request types.Request
}

type collectionItem struct {
	col types.Collection
}

func (c collectionItem) FilterValue() string { return c.col.Name }
func (c collectionItem) Title() string       { return c.col.Name }
func (c collectionItem) Description() string {
	n := len(c.col.Requests)
	if n == 1 {
		return "1 request"
	}
	return fmt.Sprintf("%d requests", n)
}

type requestItem struct {
	req types.Request
}

func (r requestItem) FilterValue() string { return string(r.req.Method) + " " + r.req.URL }
func (r requestItem) Title() string {
	return MethodBadge(string(r.req.Method)) + " " + r.req.URL
}
func (r requestItem) Description() string {
	if r.req.Name != "" {
		return r.req.Name
	}
	return ""
}

type collectionsLevel int

const (
	levelCollections collectionsLevel = iota
	levelRequests
)

type CollectionsModel struct {
	collections    []types.Collection
	colList        list.Model
	reqList        list.Model
	level          collectionsLevel
	selectedColIdx int
	visible        bool
	nameInput      textinput.Model
	naming         bool
	width          int
	height         int
}

func NewCollectionsModel() CollectionsModel {
	colList := newOverlayList("Collections")
	reqList := newOverlayList("Requests")

	nameInput := textinput.New()
	nameInput.Placeholder = "Collection name"

	return CollectionsModel{
		colList:   colList,
		reqList:   reqList,
		nameInput: nameInput,
	}
}

func newOverlayList(title string) list.Model {
	l := list.New(nil, list.NewDefaultDelegate(), 50, 20)
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.Title = title
	l.Styles.Title = styleTitle.Padding(0, 1)
	return l
}

func (m *CollectionsModel) SetCollections(cols []types.Collection) {
	m.collections = cols
	m.rebuildColList()
}

func (m *CollectionsModel) rebuildColList() {
	items := make([]list.Item, len(m.collections))
	for i, c := range m.collections {
		items[i] = collectionItem{col: c}
	}
	m.colList.SetItems(items)
}

func (m *CollectionsModel) rebuildReqList() {
	if m.selectedColIdx >= len(m.collections) {
		return
	}
	reqs := m.collections[m.selectedColIdx].Requests
	items := make([]list.Item, len(reqs))
	for i, r := range reqs {
		items[i] = requestItem{req: r}
	}
	m.reqList.SetItems(items)
}

func (m *CollectionsModel) Show() {
	m.visible = true
	m.level = levelCollections
	m.rebuildColList()
}

func (m *CollectionsModel) Hide() {
	m.visible = false
}

func (m *CollectionsModel) SetSize(w, h int) {
	m.width = w
	m.height = h
	overlayW := min(w-8, 60)
	overlayH := min(h-6, 30)
	m.colList.SetSize(overlayW-4, overlayH-6)
	m.reqList.SetSize(overlayW-4, overlayH-6)
}

func (m CollectionsModel) Update(msg tea.Msg) (CollectionsModel, tea.Cmd) {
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
					m.collections = append(m.collections, types.Collection{Name: name})
					m.rebuildColList()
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

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			if m.level == levelRequests {
				m.level = levelCollections
			} else {
				m.visible = false
			}
			return m, nil

		case "enter":
			if m.level == levelCollections {
				item, ok := m.colList.SelectedItem().(collectionItem)
				if ok {
					for i, c := range m.collections {
						if c.Name == item.col.Name {
							m.selectedColIdx = i
							break
						}
					}
					m.level = levelRequests
					m.rebuildReqList()
				}
			} else {
				item, ok := m.reqList.SelectedItem().(requestItem)
				if ok {
					m.visible = false
					return m, func() tea.Msg {
						return RequestSelectedMsg{Request: item.req}
					}
				}
			}

		case "n":
			m.naming = true
			m.nameInput.SetValue("")
			return m, m.nameInput.Focus()

		case "d":
			if m.level == levelCollections {
				idx := m.colList.Index()
				if idx >= 0 && idx < len(m.collections) {
					m.collections = append(m.collections[:idx], m.collections[idx+1:]...)
					m.rebuildColList()
				}
			} else {
				col := &m.collections[m.selectedColIdx]
				idx := m.reqList.Index()
				if idx >= 0 && idx < len(col.Requests) {
					col.Requests = append(col.Requests[:idx], col.Requests[idx+1:]...)
					m.rebuildReqList()
				}
			}
		}
	}

	if m.level == levelCollections {
		var cmd tea.Cmd
		m.colList, cmd = m.colList.Update(msg)
		return m, cmd
	}
	var cmd tea.Cmd
	m.reqList, cmd = m.reqList.Update(msg)
	return m, cmd
}

func (m CollectionsModel) View() string {
	if !m.visible {
		return ""
	}

	overlayW := min(m.width-8, 60)
	overlayH := min(m.height-6, 30)

	var content string
	if m.naming {
		content = lipgloss.JoinVertical(lipgloss.Left,
			styleTitle.Render("New Collection"),
			"",
			m.nameInput.View(),
			"",
			styleMuted.Render("Enter confirm  Esc cancel"),
		)
	} else if m.level == levelCollections {
		hints := styleMuted.Render("Enter open  n new  d delete  Esc close")
		content = lipgloss.JoinVertical(lipgloss.Left, m.colList.View(), hints)
	} else {
		hints := styleMuted.Render("Enter load  d delete  Esc back")
		content = lipgloss.JoinVertical(lipgloss.Left, m.reqList.View(), hints)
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
