package ui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Styles
var (
	subtle    = lipgloss.AdaptiveColor{Light: "#D9DCCF", Dark: "#383838"}
	highlight = lipgloss.AdaptiveColor{Light: "#874BFD", Dark: "#7D56F4"}
	special   = lipgloss.AdaptiveColor{Light: "#43BF6D", Dark: "#73F59F"}

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(highlight).
			Padding(1, 2)

	titleStyle = lipgloss.NewStyle().
			Foreground(special).
			Bold(true)
)

// Messages

// BatchMsg represents a notification that a batch of N documents was saved.
type BatchMsg int

// Model

type Model struct {
	// inputs
	batchCh   <-chan int // Listen for "N docs saved" signals
	totalJobs int

	// state
	progress   progress.Model
	processed  int
	startTime  time.Time
	throughput float64
	quitting   bool
}

func NewModel(batchCh <-chan int, totalJobs int) Model {
	return Model{
		batchCh:   batchCh,
		totalJobs: totalJobs,
		progress:  progress.New(progress.WithDefaultGradient()),
		startTime: time.Now(),
	}
}

func (m Model) Init() tea.Cmd {
	// Start listening to the batch channel immediately
	return waitForBatch(m.batchCh)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Handle Key Presses (shut down in b/w by the user)
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			m.quitting = true
			return m, tea.Quit
		}

	// Handle Window Resizes
	case tea.WindowSizeMsg:
		m.progress.Width = msg.Width - 20
		if m.progress.Width > 80 {
			m.progress.Width = 80
		}
		return m, nil

	// Handle Batch Completion (Data from Pipeline)
	case BatchMsg:
		count := int(msg)
		if count <= 0 {
			// Channel closed or empty signal
			m.quitting = true
			return m, tea.Quit
		}

		m.processed += count

		// Calculate Docs/Sec
		elapsed := time.Since(m.startTime).Seconds()
		if elapsed > 0 {
			m.throughput = float64(m.processed) / elapsed
		}

		// Update Progress Bar %
		pct := float64(m.processed) / float64(m.totalJobs)
		cmd := m.progress.SetPercent(pct)

		// Re-subscribe to waitForBatch to get the NEXT message
		return m, tea.Batch(cmd, waitForBatch(m.batchCh))

	// Progress Bar Animation
	case progress.FrameMsg:
		progressModel, cmd := m.progress.Update(msg)
		m.progress = progressModel.(progress.Model)
		return m, cmd
	}

	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return "Done!\n"
	}

	header := titleStyle.Render("XLR8 INGESTION ENGINE")

	stats := fmt.Sprintf(
		"Progress: %d/%d  |  Speed: %.2f docs/sec",
		m.processed, m.totalJobs, m.throughput,
	)

	view := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		"\n",
		m.progress.View(),
		"\n",
		stats,
		"\n\nPress 'q' to quit",
	)

	return boxStyle.Render(view)
}

// Commands

// waitForBatch is the bridge between the Go Channel and the Bubble Tea Event Loop.
// It blocks until it receives a value, then wraps it in a Msg.
func waitForBatch(ch <-chan int) tea.Cmd {
	return func() tea.Msg {
		count, ok := <-ch
		if !ok {
			// Channel closed, send 0 to signal completion
			return BatchMsg(0)
		}
		return BatchMsg(count)
	}
}
