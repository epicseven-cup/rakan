package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	types "github.com/epicseven-cup/rakan/model"
)

type historyItem struct {
	entry types.HistoryEntry
}

func (h historyItem) FilterValue() string {
	return string(h.entry.Request.Method) + " " + h.entry.Request.URL
}

func (h historyItem) Title() string {
	return MethodBadge(string(h.entry.Request.Method)) + " " +
		lipgloss.NewStyle().Foreground(colorText).Render(trimURL(h.entry.Request.URL))
}

func (h historyItem) Description() string {
	if h.entry.Response.Error != "" {
		return styleError.Render("error")
	}
	return fmt.Sprintf("%s  %dms",
		StatusBadge(h.entry.Response.StatusCode),
		h.entry.Response.Duration.Milliseconds(),
	)
}

type HistoryModel struct {
	list    list.Model
	entries []types.HistoryEntry
	active  bool
	width   int
	height  int
}

func NewHistoryModel() HistoryModel {
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = lipgloss.NewStyle().
		Foreground(colorAccent).
		Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(colorAccent).
		Padding(0, 0, 0, 1)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedTitle.
		Foreground(colorMuted)
	delegate.Styles.NormalTitle = lipgloss.NewStyle().
		Foreground(colorText).
		Padding(0, 0, 0, 2)
	delegate.Styles.NormalDesc = delegate.Styles.NormalTitle.
		Foreground(colorMuted)

	l := list.New(nil, delegate, 20, 20)
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.Title = "History"
	l.Styles.Title = styleTitle.Padding(0, 1)
	l.Styles.TitleBar = lipgloss.NewStyle().Padding(0)
	l.InfiniteScrolling = false

	return HistoryModel{list: l}
}

func (m *HistoryModel) SetSize(w, h int) {
	m.width = w
	m.height = h
	m.list.SetSize(w, h)
}

func (m *HistoryModel) SetEntries(entries []types.HistoryEntry) {
	m.entries = entries
	m.rebuildItems()
}

func (m *HistoryModel) Prepend(entry types.HistoryEntry) {
	m.entries = append([]types.HistoryEntry{entry}, m.entries...)
	m.rebuildItems()
}

func (m *HistoryModel) UpdateFirst(entry types.HistoryEntry) {
	if len(m.entries) == 0 {
		return
	}
	m.entries[0] = entry
	m.rebuildItems()
}

func (m *HistoryModel) Selected() *types.HistoryEntry {
	item, ok := m.list.SelectedItem().(historyItem)
	if !ok {
		return nil
	}
	return &item.entry
}

func (m *HistoryModel) rebuildItems() {
	items := make([]list.Item, len(m.entries))
	for i, e := range m.entries {
		items[i] = historyItem{entry: e}
	}
	m.list.SetItems(items)
}

// listItemStartRow is the absolute terminal row where list items begin:
// row 0 = app title bar, row 1 = panel top border, row 2 = list title.
const listItemStartRow = 3

func (m HistoryModel) Update(msg tea.Msg) (HistoryModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "d" {
			idx := m.list.Index()
			if idx >= 0 && idx < len(m.entries) {
				m.entries = append(m.entries[:idx], m.entries[idx+1:]...)
				m.rebuildItems()
				return m, nil
			}
		}

	case tea.MouseMsg:
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
			relY := msg.Y - listItemStartRow
			if relY >= 0 {
				// default delegate: 2 lines per item (title + description)
				idx := relY / 2
				if idx < len(m.entries) {
					m.list.Select(idx)
				}
			}
			return m, nil
		}
		// wheel scroll and other mouse events go to the list
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m HistoryModel) View() string {
	if m.active {
		m.list.Title = "History"
	} else {
		m.list.Title = "History  ^H"
	}
	if len(m.entries) == 0 {
		return lipgloss.NewStyle().
			Width(m.width).
			Height(m.height).
			Foreground(colorMuted).
			Align(lipgloss.Center, lipgloss.Center).
			Render("No history yet\n\n" + styleMuted.Render("^H to focus"))
	}
	return m.list.View()
}

func trimURL(url string) string {
	if len(url) > 30 {
		return url[:27] + "..."
	}
	return url
}
