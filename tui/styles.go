package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	colorBg           = lipgloss.Color("#1a1b26")
	colorSurface      = lipgloss.Color("#24283b")
	colorBorder       = lipgloss.Color("#3b4261")
	colorBorderActive = lipgloss.Color("#7aa2f7")
	colorText         = lipgloss.Color("#c0caf5")
	colorMuted        = lipgloss.Color("#565f89")
	colorAccent       = lipgloss.Color("#7aa2f7")
	colorSuccess      = lipgloss.Color("#9ece6a")
	colorWarning      = lipgloss.Color("#e0af68")
	colorError        = lipgloss.Color("#f7768e")
	colorPurple       = lipgloss.Color("#9d7cd8")
	colorCyan         = lipgloss.Color("#7dcfff")
	colorBlueLit      = lipgloss.Color("#2ac3de")
)

var methodColors = map[string]lipgloss.Color{
	"GET":     colorSuccess,
	"POST":    colorAccent,
	"PUT":     colorWarning,
	"PATCH":   colorPurple,
	"DELETE":  colorError,
	"HEAD":    colorCyan,
	"OPTIONS": colorMuted,
	"TRACE":   colorMuted,
}

var (
	styleBase = lipgloss.NewStyle().
			Foreground(colorText)

	styleMuted = lipgloss.NewStyle().
			Foreground(colorMuted)

	styleTitle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)

	styleTab = lipgloss.NewStyle().
			Foreground(colorMuted).
			Padding(0, 1)

	styleTabActive = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true).
			Padding(0, 1).
			Underline(true)

	styleStatusBar = lipgloss.NewStyle().
			Background(colorSurface).
			Foreground(colorText).
			Padding(0, 1)

	styleKey = lipgloss.NewStyle().
			Foreground(colorCyan)

	styleError = lipgloss.NewStyle().
			Foreground(colorError)

	styleInsertBadge = lipgloss.NewStyle().
				Foreground(colorBg).
				Background(colorBlueLit).
				Padding(0, 1).
				Bold(true)

	styleNormalBadge = lipgloss.NewStyle().
				Foreground(colorBg).
				Background(colorMuted).
				Padding(0, 1).
				Bold(true)

	styleTitleBar = lipgloss.NewStyle().
			Background(colorSurface).
			Foreground(colorAccent).
			Bold(true).
			Padding(0, 1)
)

func MethodBadge(method string) string {
	color, ok := methodColors[method]
	if !ok {
		color = colorMuted
	}
	return lipgloss.NewStyle().
		Foreground(colorBg).
		Background(color).
		Padding(0, 1).
		Bold(true).
		Render(method)
}

func StatusBadge(code int) string {
	var color lipgloss.Color
	switch {
	case code >= 200 && code < 300:
		color = colorSuccess
	case code >= 300 && code < 400:
		color = colorCyan
	case code >= 400 && code < 500:
		color = colorWarning
	case code >= 500:
		color = colorError
	default:
		color = colorMuted
	}
	return lipgloss.NewStyle().
		Foreground(colorBg).
		Background(color).
		Padding(0, 1).
		Bold(true).
		Render(fmt.Sprintf("%d", code))
}

func panelBorderStyle(active bool) lipgloss.Style {
	s := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder)
	if active {
		s = s.BorderForeground(colorBorderActive)
	}
	return s
}

// labeledBox renders a rounded box with label embedded in the top border line.
// w is the total outer width (including border chars). h=0 means auto height.
func labeledBox(label, content string, active bool, w, h int) string {
	var borderFg, labelFg lipgloss.Color
	if active {
		borderFg = colorBorderActive
		labelFg = colorBorderActive
	} else {
		borderFg = colorBorder
		labelFg = colorMuted
	}
	r := func(s string) string {
		return lipgloss.NewStyle().Foreground(borderFg).Render(s)
	}
	styledLabel := lipgloss.NewStyle().Foreground(labelFg).Render(" " + label + " ")
	labelW := lipgloss.Width(styledLabel)

	innerW := w - 2 // chars between ╭ and ╮
	if innerW < 1 {
		innerW = 1
	}
	dashAfterLabel := innerW - 1 - labelW
	if dashAfterLabel < 0 {
		dashAfterLabel = 0
	}
	topLine := r("╭") + r("─") + styledLabel + r(strings.Repeat("─", dashAfterLabel)) + r("╮")
	botLine := r("╰") + r(strings.Repeat("─", innerW)) + r("╯")

	// Content area: 1 space padding each side inside │ │
	contentW := innerW - 2
	if contentW < 0 {
		contentW = 0
	}
	var rendered string
	if h > 0 {
		rendered = lipgloss.NewStyle().Width(contentW).Height(h - 2).Render(content)
	} else {
		rendered = lipgloss.NewStyle().Width(contentW).Render(content)
	}

	var sb strings.Builder
	sb.WriteString(topLine)
	for _, line := range strings.Split(rendered, "\n") {
		sb.WriteString("\n" + r("│") + " " + line + " " + r("│"))
	}
	sb.WriteString("\n" + botLine)
	return sb.String()
}
