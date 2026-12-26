package tui

import (
	"fmt"
	"slices"
	"strings"

	"com.stochX/internal"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// 1. Custom messages sent back from background goroutines
type dataLoadedMsg struct {
	startPrice float64
	result     internal.SimulationResult
}

type errMsg struct{ err error }

// 2. State: everything the screen needs to remember
type Model struct {
	input      textinput.Model
	symbol     string
	days       int
	numPaths   int
	loading    bool
	err        error
	startPrice float64
	result     internal.SimulationResult
}

func NewModel(symbol string, days, numPaths int) Model {
	ti := textinput.New()
	ti.Placeholder = "symbol"
	ti.CharLimit = 20
	ti.Width = 30

	return Model{
		input:    ti,
		symbol:   symbol,
		days:     days,
		numPaths: numPaths,
		loading:  true,
	}
}

// 3. Init: runs once at startup, kicks off the fetch asynchronously
func (m Model) Init() tea.Cmd {
	return m.fetchAndSimulate()
}

func (m Model) fetchAndSimulate() tea.Cmd {
	return func() tea.Msg {
		res, err := internal.FetchHistory(m.symbol, "1y", "1d")
		if err != nil {
			return errMsg{err}
		}

		candles, err := internal.Norm(res)
		if err != nil {
			return errMsg{err}
		}

		vc := internal.ValidateCandle(candles)
		if len(vc) < 2 {
			return errMsg{fmt.Errorf("not enough valid candles: %d", len(vc))}
		}

		logret := internal.CalculateLogReturn(vc)
		mean := internal.CalculateMean(logret)
		vol := internal.CalculateVolatility(logret)
		startPrice := vc[len(vc)-1].Close

		paths := internal.SimulateMonteCarlo(startPrice, mean, vol, m.days, m.numPaths)
		result := internal.AnalyzeResults(paths, startPrice)

		return dataLoadedMsg{
			startPrice: startPrice,
			result:     result,
		}
	}
}

// 4. Update: reacts to messages and key presses
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case dataLoadedMsg:
		m.loading = false
		m.err = nil
		m.startPrice = msg.startPrice
		m.result = msg.result
		return m, nil

	case errMsg:
		m.loading = false
		m.err = msg.err
		return m, nil
	}
	if m.input.Focused() {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "enter":
				sym := strings.ToUpper(strings.TrimSpace(m.input.Value()))
				m.input.Blur()
				if sym != "" {
					m.symbol = sym
					m.loading = true
					m.err = nil
					return m, m.fetchAndSimulate()
				}
				return m, nil

			case "esc":
				m.input.Blur()
				return m, nil
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}
	}

	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "r":
			m.loading = true
			return m, m.fetchAndSimulate()
		case "/":
			m.input.SetValue("")
			m.input.Focus()
			return m, textinput.Blink
		}
	}

	return m, nil
}

// 5. View: turns current state into a string
func (m Model) View() string {
	br := m.result.FinalPrice
	slices.Sort(br)

	searchBox := fmt.Sprintf("Search: %s\n\n", m.input.View())
	footerStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Background(lipgloss.Color("235")).Padding(0, 1)
	footer := footerStyle.Render("[/] search  [r] re-run  [q] quit")

	card := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63")).Padding(1, 2)
	met := fmt.Sprintf("StochX — %s\nStart Price: %.2f | Horizon: %d days | Paths: %d\n\n"+
		"Mean:              %.2f\n"+
		"Median:            %.2f\n"+
		"P5 (downside):     %.2f\n"+
		"P95 (upside):      %.2f\n"+
		"Profit Prob:       %.1f%%\n\n",
		m.symbol, m.startPrice, m.days, m.numPaths,
		m.result.Mean,
		m.result.Median,
		m.result.P5,
		m.result.P95,
		m.result.ProfitProbability*100)

	metricsBox := card.Render(met)

	histText := renderHistogram(m.result.FinalPrice, 12, 24)

	histbox := lipgloss.NewStyle().Border(lipgloss.DoubleBorder()).Background(lipgloss.Color("234")).Padding(0, 1)
	hist := histbox.Render(histText)

	if m.err != nil {
		return fmt.Sprintf("Error: %v\n\n[q] quit\n", m.err)
	}
	if m.loading {
		return fmt.Sprintf("Loading %s (%d days, %d paths)...\n\n[q] quit\n", m.symbol, m.days, m.numPaths)
	}

	content := lipgloss.JoinHorizontal(lipgloss.Top, metricsBox, " ", hist)
	ui := lipgloss.JoinVertical(lipgloss.Left, searchBox, content, footer)

	return ui
}

func renderHistogram(prices []float64, numBins, maxBarWidth int) string {
	if len(prices) == 0 || numBins <= 0 {
		return "no data"
	}

	sorted := make([]float64, len(prices))
	copy(sorted, prices)
	slices.Sort(sorted)

	minVal, maxVal := sorted[0], sorted[len(sorted)-1]
	binWidth := (maxVal - minVal) / float64(numBins)
	if binWidth == 0 {
		return "all prices identical"
	}

	bins := make([]int, numBins)
	for _, p := range sorted {
		idx := int((p - minVal) / binWidth)
		if idx >= numBins {
			idx = numBins - 1
		}
		bins[idx]++
	}

	maxCount := 0
	for _, count := range bins {
		if count > maxCount {
			maxCount = count
		}
	}

	var b strings.Builder
	for i, count := range bins {
		low := minVal + float64(i)*binWidth
		barLen := int(float64(count) / float64(maxCount) * float64(maxBarWidth))
		bar := strings.Repeat("█", barLen)
		fmt.Fprintf(&b, "%7.2f │ %-*s (%d)\n", low, maxBarWidth, bar, count)
	}

	return strings.TrimSuffix(b.String(), "\n")
}
