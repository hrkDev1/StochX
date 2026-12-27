package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"com.stochX/internal"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// 1. Custom messages sent back from background goroutines
type dataLoadedMsg struct {
	startPrice float64
	result     internal.SimulationResult
	vol        float64
	mean       float64
	logReturns []float64
}

type debounceMsg struct {
	query string
	seq   int
}

type errMsg struct{ err error }

type searchResultsMsg struct {
	results []internal.SearchResult
	seq     int
}

func searchSymbolsCmd(query string, seq int) tea.Cmd {
	return func() tea.Msg {
		results, err := internal.Search(query)
		if err != nil {
			return nil // silently ignore autocomplete errors so the dashboard stays usable
		}
		return searchResultsMsg{results: results, seq: seq}
	}
}

// 2. State: everything the screen needs to remember
type Model struct {
	input         textinput.Model
	symbol        string
	days          int
	numPaths      int
	loading       bool
	err           error
	startPrice    float64
	result        internal.SimulationResult
	searchResults []internal.SearchResult
	selectedIdex  int
	searchSeq     int
	mean          float64
	vol           float64
	hasData       bool
	simModel      internal.SimModel
	logReturns    []float64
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

func (m *Model) runSimulation() {
	if !m.hasData {
		return
	}
	paths := internal.SimulateMonteCarlo(m.simModel, m.logReturns, m.startPrice, m.mean, m.vol, m.days, m.numPaths)
	m.result = internal.AnalyzeResults(paths, m.startPrice)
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

		paths := internal.SimulateMonteCarlo(m.simModel, m.logReturns, m.startPrice, m.mean, m.vol, m.days, m.numPaths)
		result := internal.AnalyzeResults(paths, startPrice)

		return dataLoadedMsg{
			startPrice: startPrice,
			result:     result,
			vol:        vol,
			mean:       mean,
		}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case dataLoadedMsg:
		m.loading = false
		m.err = nil
		m.startPrice = msg.startPrice
		m.mean = msg.mean
		m.vol = msg.vol
		m.hasData = true
		m.result = msg.result
		return m, nil

	case errMsg:
		m.loading = false
		m.err = msg.err
		return m, nil

	case debounceMsg:
		if msg.seq == m.searchSeq && len(strings.TrimSpace(msg.query)) >= 2 {
			return m, searchSymbolsCmd(msg.query, msg.seq)
		}
		return m, nil

	case searchResultsMsg:
		if msg.seq == m.searchSeq {
			m.searchResults = msg.results
			m.selectedIdex = 0
		}
		return m, nil
	}

	if m.input.Focused() {
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			switch keyMsg.String() {
			case "enter":
				var sym string
				if len(m.searchResults) > 0 && m.selectedIdex < len(m.searchResults) {
					sym = m.searchResults[m.selectedIdex].Symbol
				} else {
					sym = strings.ToUpper(strings.TrimSpace(m.input.Value()))
				}
				m.input.Blur()
				m.searchResults = nil
				m.selectedIdex = 0
				if sym != "" {
					m.symbol = sym
					m.loading = true
					m.err = nil
					return m, m.fetchAndSimulate()
				}
				return m, nil

			case "esc":
				m.input.Blur()
				m.searchResults = nil
				m.selectedIdex = 0
				return m, nil

			case "up":
				if m.selectedIdex > 0 {
					m.selectedIdex--
				}
				return m, nil

			case "down":
				if m.selectedIdex < len(m.searchResults)-1 {
					m.selectedIdex++
				}
				return m, nil

			case "m":
				if m.simModel == internal.ModelGBM {
					m.simModel = internal.ModelBootstrap
				} else {
					m.simModel = internal.ModelGBM
				}
				m.runSimulation()
				return m, nil
			}
		}

		prevVal := m.input.Value()
		var cmds []tea.Cmd
		var inputCmd tea.Cmd
		m.input, inputCmd = m.input.Update(msg)
		cmds = append(cmds, inputCmd)

		if m.input.Value() != prevVal {
			m.searchSeq++
			seq := m.searchSeq
			query := m.input.Value()
			if len(strings.TrimSpace(query)) < 2 {
				m.searchResults = nil
				m.selectedIdex = 0
			} else {
				cmds = append(cmds, tea.Tick(250*time.Millisecond, func(t time.Time) tea.Msg {
					return debounceMsg{query: query, seq: seq}
				}))
			}
		}
		return m, tea.Batch(cmds...)
	}

	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "/":
			m.input.SetValue("")
			m.searchResults = nil
			m.selectedIdex = 0
			m.input.Focus()
			return m, textinput.Blink

		case "r":
			m.runSimulation()
			return m, nil
		case "left", "h":
			if m.days == 1 {
				return m, nil
			}
			if m.days > 15 {
				m.days -= 15
			} else {
				m.days = 1
			}
			m.runSimulation()
			return m, nil
		case "right", "l":
			m.days += 15
			m.runSimulation()
			return m, nil
		case "down", "j":
			if m.numPaths <= 500 {
				return m, nil
			}
			if m.numPaths > 500 {
				m.numPaths -= 500
			}
			m.runSimulation()
			return m, nil
		case "up", "k":
			m.numPaths += 500
			m.runSimulation()
			return m, nil
		}
	}

	return m, nil
}

// 5. View: turns current state into a string
func (m Model) View() string {
	searchBox := fmt.Sprintf("Search: %s\n\n", m.input.View())
	footerStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Background(lipgloss.Color("235")).Padding(0, 1)
	footer := footerStyle.Render("[/] search  [←/→] days  [↑/↓] paths  [r] re-run  [q] quit")

	card := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63")).Padding(1, 2)
	met := fmt.Sprintf("StochX — %s\nStart Price: %.2f | Horizon: %d days | Paths: %d\n\n"+
		"Mean:              %.2f\n"+
		"Median:            %.2f\n"+
		"P5 (downside):     %.2f\n"+
		"P95 (upside):      %.2f\n"+
		"Profit Prob:       %.1f%%\n\n"+
		"VaR 95%%:           %.2f\n"+
		"VaR 99%%:           %.2f\n"+
		"CVaR 95%%:          %.2f\n"+
		"Avg Max Drawdown:  %.1f%%\n"+
		"P95 Max Drawdown:  %.1f%%\n",
		m.symbol, m.startPrice, m.days, m.numPaths,
		m.result.Mean,
		m.result.Median,
		m.result.P5,
		m.result.P95,
		m.result.ProfitProbability*100,
		m.result.VaR95,
		m.result.VaR99,
		m.result.CVaR95,
		m.result.AvgMaxDrawdown*100,
		m.result.P95MaxDrawdown*100,
	)

	metricsBox := card.Render(met)

	histText := renderHistogram(m.result.FinalPrice, 12, 24)

	histbox := lipgloss.NewStyle().Border(lipgloss.DoubleBorder()).Background(lipgloss.Color("234")).Padding(0, 1)
	hist := histbox.Render(histText)

	var dropdown string
	if m.input.Focused() && len(m.searchResults) > 0 {
		normal := lipgloss.NewStyle().Padding(0, 1)
		selected := lipgloss.NewStyle().
			Padding(0, 1).
			Foreground(lipgloss.Color("0")).
			Background(lipgloss.Color("63")).
			Bold(true)

		var b strings.Builder
		for i, r := range m.searchResults {
			line := fmt.Sprintf("%-14s  %-28s  [%s]", r.Symbol, r.Name, r.Exchange)
			if i == m.selectedIdex {
				b.WriteString(selected.Render(line))
			} else {
				b.WriteString(normal.Render(line))
			}
			if i < len(m.searchResults)-1 {
				b.WriteByte('\n')
			}
		}

		dropStyle := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(0, 0)
		dropdown = dropStyle.Render(b.String())
	}

	if m.err != nil {
		return fmt.Sprintf("Error: %v\n\n[q] quit\n", m.err)
	}
	if m.loading {
		return fmt.Sprintf("Loading %s (%d days, %d paths)...\n\n[q] quit\n", m.symbol, m.days, m.numPaths)
	}

	content := lipgloss.JoinHorizontal(lipgloss.Top, metricsBox, " ", hist)

	if dropdown != "" {
		return lipgloss.JoinVertical(lipgloss.Left, searchBox, dropdown, content, footer)
	}
	return lipgloss.JoinVertical(lipgloss.Left, searchBox, content, footer)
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
