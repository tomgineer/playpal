package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/progress"
)

type model struct {
	cwd         string
	entries     []entry
	selected    int
	scroll      int
	width       int
	height      int
	queue       []string
	queueIndex  int
	currentSong string
	currentPath string
	errText     string
	player      *Player
	styles      Styles
	theme       Theme
	progress    progress.Model
}

type tickMsg time.Time
type trackEndedMsg struct{}

// NewModel builds the initial Bubble Tea model.
func NewModel() (model, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return model{}, err
	}

	entries, err := LoadEntries(cwd)
	if err != nil {
		return model{}, err
	}

	theme := DefaultTheme
	styles := NewStyles(theme)
	bar := progress.New(
		progress.WithScaledGradient(string(theme.ProgressFull), string(theme.ProgressEmpty)),
	)
	return model{
		cwd:      cwd,
		entries:  entries,
		player:   NewPlayer(),
		styles:   styles,
		theme:    theme,
		progress: bar,
	}, nil
}

func (m model) Init() tea.Cmd {
	return startTick()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.progress.Width = max(10, m.width-4)
		m.ensureVisible()
		return m, nil
	case progress.FrameMsg:
		var cmd tea.Cmd
		var updated tea.Model
		updated, cmd = m.progress.Update(msg)
		if progressModel, ok := updated.(progress.Model); ok {
			m.progress = progressModel
		}
		return m, cmd
	case tea.KeyMsg:
		return m.handleKey(msg)
	case tickMsg:
		return m.handleTick()
	case trackEndedMsg:
		return m.handleTrackEnded()
	}

	return m, nil
}

func (m model) View() string {
	return RenderLayout(m)
}

func (m *model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		_ = m.player.Stop()
		return *m, tea.Quit
	case "esc":
		_ = m.player.Stop()
		return *m, tea.Quit
	case "up", "k":
		m.moveSelection(-1)
	case "down", "j":
		m.moveSelection(1)
	case "left":
		m.player.SeekRelative(-10 * time.Second)
	case "right":
		m.player.SeekRelative(10 * time.Second)
	case " ", "space":
		m.player.TogglePause()
	case "enter":
		return m.handleEnter()
	}

	if drivePath, ok := drivePathForKey(msg.String()); ok {
		return *m, m.changeDir(drivePath)
	}

	return *m, nil
}

func (m *model) handleEnter() (tea.Model, tea.Cmd) {
	if len(m.entries) == 0 {
		return *m, nil
	}

	selected := m.entries[m.selected]
	switch selected.Kind {
	case entryUp, entryDir:
		return *m, m.changeDir(normalizeDriveRoot(selected.Path))
	case entryFile:
		return *m, m.startQueueFromSelection()
	}

	return *m, nil
}

func (m *model) handleTick() (tea.Model, tea.Cmd) {
	current, total, ok := m.player.Progress()
	if ok && total > 0 {
		percent := float64(current) / float64(total)
		cmd := m.progress.SetPercent(percent)
		return *m, tea.Batch(startTick(), cmd)
	}

	return *m, startTick()
}

func (m *model) handleTrackEnded() (tea.Model, tea.Cmd) {
	if m.queueIndex+1 >= len(m.queue) {
		m.queue = nil
		m.queueIndex = 0
		m.currentSong = ""
		m.currentPath = ""
		return *m, nil
	}

	m.queueIndex++
	return *m, m.playFile(m.queue[m.queueIndex])
}

func (m *model) changeDir(path string) tea.Cmd {
	_ = m.player.Stop()

	entries, err := LoadEntries(path)
	if err != nil {
		m.errText = err.Error()
		return nil
	}

	m.cwd = path
	m.entries = entries
	m.selected = 0
	m.scroll = 0
	m.errText = ""
	m.queue = nil
	m.queueIndex = 0
	m.currentSong = ""
	m.currentPath = ""
	return nil
}

func (m *model) moveSelection(delta int) {
	if len(m.entries) == 0 {
		return
	}

	m.selected += delta
	if m.selected < 0 {
		m.selected = 0
	}
	if m.selected >= len(m.entries) {
		m.selected = len(m.entries) - 1
	}
	m.ensureVisible()
}

func (m *model) ensureVisible() {
	if m.height == 0 {
		return
	}

	listHeight := listViewportHeight(m)
	if listHeight <= 0 {
		return
	}

	if m.selected < m.scroll {
		m.scroll = m.selected
	}
	if m.selected >= m.scroll+listHeight {
		m.scroll = m.selected - listHeight + 1
	}
}

func (m *model) startQueueFromSelection() tea.Cmd {
	var queue []string
	for i := m.selected; i < len(m.entries); i++ {
		if m.entries[i].Kind == entryFile {
			queue = append(queue, m.entries[i].Path)
		}
	}

	if len(queue) == 0 {
		return nil
	}

	m.queue = queue
	m.queueIndex = 0
	return m.playFile(queue[0])
}

func (m *model) playFile(path string) tea.Cmd {
	done, err := m.player.Play(path)
	if err != nil {
		m.errText = err.Error()
		return nil
	}

	m.currentSong = filepath.Base(path)
	m.currentPath = path
	m.errText = ""
	reset := m.progress.SetPercent(0)
	return tea.Batch(waitForTrackEnd(done), reset)
}

func waitForTrackEnd(done <-chan struct{}) tea.Cmd {
	return func() tea.Msg {
		<-done
		return trackEndedMsg{}
	}
}

func startTick() tea.Cmd {
	return tea.Tick(200*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func listViewportHeight(m *model) int {
	headerHeight := HeaderHeight()
	drivesHeight := DrivesHeight()
	footerHeight := FooterHeight(*m)
	height := m.height - headerHeight - drivesHeight - footerHeight
	if height < 3 {
		return 1
	}
	return height
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func formatDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	minutes := int(d.Minutes())
	seconds := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}
