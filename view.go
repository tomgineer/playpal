package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// RenderLayout builds the full-screen UI.
func RenderLayout(m model) string {
	if m.width == 0 || m.height == 0 {
		return "loading..."
	}

	header := renderHeader(m)
	drives := renderDrivesRow(m)
	list := renderList(m)
	footer := renderFooter(m)

	return lipgloss.JoinVertical(lipgloss.Left, header, drives, list, footer)
}

func renderHeader(m model) string {
	title := lipgloss.NewStyle().Bold(true).Render("Playpal v1.5")
	labelStyle := m.styles.Muted
	valueStyle := lipgloss.NewStyle().Foreground(m.theme.Accent)
	lines := []string{
		title,
		labelStyle.Render("Author: ") + valueStyle.Render("Tom Papatolis"),
		labelStyle.Render("GitHub: ") + valueStyle.Render("https://github.com/tomgineer/playpal"),
	}

	header := lipgloss.JoinVertical(lipgloss.Left, lines...)
	return sectionStyle(m).Render(m.styles.Header.Width(sectionContentWidth(m)).Render(header))
}

func renderDrivesRow(m model) string {
	drives := listAvailableDrives()
	contentWidth := sectionContentWidth(m)
	if len(drives) == 0 {
		line := m.styles.Muted.Render("Drives: none")
		return sectionStyle(m).Render(m.styles.Footer.Width(contentWidth).Render(line))
	}

	keyStyle := lipgloss.NewStyle().Foreground(m.theme.Accent).Bold(true)
	labelStyle := m.styles.Muted
	valueStyle := lipgloss.NewStyle().Foreground(m.theme.BodyFG)
	selectedStyle := lipgloss.NewStyle().
		Foreground(m.theme.SelectedFG).
		Background(m.theme.SelectedBG).
		Bold(true)

	parts := make([]string, 0, len(drives))
	for _, drive := range drives {
		letter := strings.TrimSuffix(strings.ToUpper(drive.Path), ":\\")
		label := ""
		if len(drive.Name) > len(letter)+1 {
			label = drive.Name[len(letter)+1:]
		}

		display := drive.Name
		if display == "" {
			display = letter + ":"
		}

		var chunk string
		if isCurrentDrive(m.cwd, drive.Path) {
			chunk = selectedStyle.Render(display)
		} else {
			chunk = keyStyle.Render(letter) + labelStyle.Render(":") + valueStyle.Render(label)
		}
		parts = append(parts, chunk)
	}

	line := "Drives: " + strings.Join(parts, "   ")
	return sectionStyle(m).Render(m.styles.Footer.Width(contentWidth).Render(line))
}

func renderList(m model) string {
	height := listViewportHeight(&m)
	contentHeight := height - 2
	if contentHeight < 1 {
		contentHeight = 1
	}
	if len(m.entries) == 0 {
		empty := m.styles.Muted.Render("No files found.")
		return sectionStyle(m).
			Height(height).
			Render(lipgloss.NewStyle().Width(sectionContentWidth(m)).Height(contentHeight).Render(empty))
	}

	start := m.scroll
	end := m.scroll + contentHeight
	if end > len(m.entries) {
		end = len(m.entries)
	}

	lines := make([]string, 0, contentHeight)
	for i := start; i < end; i++ {
		line := renderEntry(m, m.entries[i], i == m.selected)
		lines = append(lines, line)
	}

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)
	return sectionStyle(m).
		Height(height).
		Render(lipgloss.NewStyle().Width(sectionContentWidth(m)).Height(contentHeight).Render(content))
}

func renderEntry(m model, entry entry, selected bool) string {
	label := entry.Name
	switch entry.Kind {
	case entryDir:
		if isDrivePath(entry.Path) {
			label = entry.Name
		} else {
			label = fmt.Sprintf("%s/", entry.Name)
		}
	case entryUp:
		label = entry.Name
	}

	style := m.styles.ListItem
	switch entry.Kind {
	case entryDir:
		style = m.styles.ListDir
	case entryUp:
		style = m.styles.ListUp
	}

	if selected {
		style = m.styles.ListSelected
	}
	if entry.Kind == entryFile && entry.Path == m.currentPath {
		style = m.styles.ListPlaying
	}

	return style.Render(label)
}

func isDrivePath(path string) bool {
	return len(path) == 3 && strings.HasSuffix(path, ":\\")
}

func isCurrentDrive(currentPath, drivePath string) bool {
	if currentPath == "" || drivePath == "" {
		return false
	}
	return strings.HasPrefix(strings.ToUpper(currentPath), strings.ToUpper(drivePath))
}

func renderFooter(m model) string {
	nowPlaying := "Stopped"
	if m.currentSong != "" {
		nowPlaying = fmt.Sprintf("Playing: %s", m.currentSong)
	}

	current, total, ok := m.player.Progress()
	timeInfo := "--:-- / --:--"
	if ok && total > 0 {
		timeInfo = fmt.Sprintf("%s / %s", formatDuration(current), formatDuration(total))
	}

	if m.errText != "" {
		nowPlaying = m.styles.Error.Render(m.errText)
	}

	bar := m.progress.View()
	infoLine := fmt.Sprintf("%s  |  %s", nowPlaying, timeInfo)

	contentWidth := sectionContentWidth(m)
	lines := []string{
		m.styles.Footer.Width(contentWidth).Render(infoLine),
		m.styles.Footer.Width(contentWidth).Render(bar),
	}

	footer := lipgloss.JoinVertical(lipgloss.Left, lines...)
	footerBox := sectionStyle(m).Render(m.styles.Footer.Width(sectionContentWidth(m)).Render(footer))
	helpLine := renderHelpLine(m)
	if m.width > 2 {
		helpLine = lipgloss.NewStyle().MaxWidth(sectionOuterWidth(m) - 2).Render(helpLine)
	}
	helpLine = lipgloss.NewStyle().
		Width(sectionOuterWidth(m)).
		Padding(0, 1).
		Render(helpLine)
	return lipgloss.JoinVertical(lipgloss.Left, footerBox, helpLine)
}

// HeaderHeight returns the number of lines in the header.
func HeaderHeight() int {
	return 5
}

// DrivesHeight returns the number of lines used by the drives row.
func DrivesHeight() int {
	return 3
}

// FooterHeight returns the number of lines used by the footer.
func FooterHeight(m model) int {
	_ = m
	return 8
}

func sectionStyle(m model) lipgloss.Style {
	return lipgloss.NewStyle().
		Width(sectionOuterWidth(m)).
		Border(lipgloss.NormalBorder()).
		BorderForeground(m.theme.SelectedBG).
		Padding(0, 1)
}

func sectionContentWidth(m model) int {
	width := sectionOuterWidth(m) - 4
	if width < 1 {
		return 1
	}
	return width
}

func sectionOuterWidth(m model) int {
	width := m.width - 2
	if width < 1 {
		return 1
	}
	return width
}

func renderHelpLine(m model) string {
	keyStyle := lipgloss.NewStyle().
		Foreground(m.theme.Accent).
		Bold(true)
	muted := m.styles.Muted

	sep := muted.Render("   ")
	return keyStyle.Render("Esc") + muted.Render(" quit") +
		sep + keyStyle.Render("Enter") + muted.Render(" play/open") +
		sep + keyStyle.Render("Space") + muted.Render(" pause/resume") +
		sep + keyStyle.Render("\u2191/\u2193") + muted.Render(" move") +
		sep + keyStyle.Render("\u2190/\u2192") + muted.Render(" seek \u00b110s") +
		sep + keyStyle.Render("Letter") + muted.Render(" jump drive")
}
