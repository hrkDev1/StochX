package tui

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"com.stochX/internal"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var ranges = []string{"6mo", "1y", "2y", "5y"}

type wlData struct {
	Symbols []string `json:"symbols"`
	Range   string   `json:"range,omitempty"`
}

func wlPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ".stochx_watchlist.json"
	}
	return filepath.Join(dir, "stochx", "watchlist.json")
}

func okRange(r string) bool {
	return slices.Contains(ranges, r)
}

func loadWL() wlData {
	var wl wlData
	b, err := os.ReadFile(wlPath())
	if err != nil {
		return wl
	}
	_ = json.Unmarshal(b, &wl)
	return wl
}

func (m *Model) saveWL() {
	syms := make([]string, 0, len(m.tabs))
	for _, st := range m.tabs {
		if st.symbol != "" {
			syms = append(syms, st.symbol)
		}
	}
	if len(syms) == 0 {
		return
	}
	b, err := json.MarshalIndent(wlData{Symbols: syms, Range: m.rng}, "", "  ")
	if err != nil {
		return
	}
	p := wlPath()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	_ = os.WriteFile(p, b, 0o644)
}

// 1. Custom messages sent back from background goroutines
type dataLoadedMsg struct {
	sym         string
	rng         string
	startPrice  float64
	result      internal.SimulationResult
	convergence []internal.ConvPoint
	vol         float64
	mean        float64
	logReturns  []float64
	candles     []internal.Candle
	skew        float64
	excessKurt  float64
	sigma       float64
	days        int
	numPaths    int
	simModel    internal.SimModel
}

type debounceMsg struct {
	query string
	seq   int
}

type errMsg struct {
	sym string
	err error
}

type backtestMsg struct {
	sym     string
	results internal.BacktestResult
}

type stk struct {
	symbol      string
	loading     bool
	err         error
	startPrice  float64
	result      internal.SimulationResult
	mean        float64
	vol         float64
	hasData     bool
	logReturns  []float64
	skew        float64
	excessKurt  float64
	sigma       float64
	compare     internal.ModelComp
	hascomp     bool
	showcomp    bool
	convergence []internal.ConvPoint
	candles     []internal.Candle
	backtest    internal.BacktestResult
	hastest     bool
	showBT      bool
	btRun       bool
	rng         string
	days        int
	numPaths    int
	simModel    internal.SimModel
}

type searchResultsMsg struct {
	results []internal.SearchResult
	seq     int
}

func searchSymbolsCmd(query string, seq int) tea.Cmd {
	return func() tea.Msg {
		results, err := internal.Search(query)
		if err != nil {
			return nil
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
	skew          float64
	excessKurt    float64
	sigma         float64
	compare       internal.ModelComp
	hascomp       bool
	showcomp      bool
	convergence   []internal.ConvPoint
	candles       []internal.Candle
	backtest      internal.BacktestResult
	hastest       bool
	showBT        bool
	btRun         bool
	showConv      bool
	rng           string
	tabs          []stk
	tabIdx        int
}

func NewModel(symbol string, days, numPaths int) Model {
	ti := textinput.New()
	ti.Placeholder = "symbol"
	ti.CharLimit = 20
	ti.Width = 30

	rng := "1y"
	wl := loadWL()
	if okRange(wl.Range) {
		rng = wl.Range
	}

	var syms []string
	seen := make(map[string]bool)
	for _, s := range wl.Symbols {
		s = strings.ToUpper(strings.TrimSpace(s))
		if s != "" && !seen[s] {
			seen[s] = true
			syms = append(syms, s)
		}
	}
	if len(syms) == 0 {
		if symbol != "" {
			syms = []string{strings.ToUpper(strings.TrimSpace(symbol))}
		} else {
			syms = []string{"RELIANCE.NS"}
		}
	}

	tabs := make([]stk, 0, len(syms))
	for _, s := range syms {
		tabs = append(tabs, stk{
			symbol:   s,
			loading:  true,
			rng:      rng,
			days:     days,
			numPaths: numPaths,
		})
	}

	return Model{
		input:    ti,
		symbol:   syms[0],
		days:     days,
		numPaths: numPaths,
		loading:  true,
		rng:      rng,
		tabs:     tabs,
		tabIdx:   0,
	}
}

func (m *Model) findTab(sym string) int {
	for i := range m.tabs {
		if m.tabs[i].symbol == sym {
			return i
		}
	}
	return -1
}

func (m *Model) saveTab() {
	if m.tabIdx < 0 || m.tabIdx >= len(m.tabs) {
		return
	}
	m.tabs[m.tabIdx] = stk{
		symbol:      m.symbol,
		loading:     m.loading,
		err:         m.err,
		startPrice:  m.startPrice,
		result:      m.result,
		mean:        m.mean,
		vol:         m.vol,
		hasData:     m.hasData,
		logReturns:  m.logReturns,
		skew:        m.skew,
		excessKurt:  m.excessKurt,
		sigma:       m.sigma,
		compare:     m.compare,
		hascomp:     m.hascomp,
		showcomp:    m.showcomp,
		convergence: m.convergence,
		candles:     m.candles,
		backtest:    m.backtest,
		hastest:     m.hastest,
		showBT:      m.showBT,
		btRun:       m.btRun,
		rng:         m.rng,
		days:        m.days,
		numPaths:    m.numPaths,
		simModel:    m.simModel,
	}
}

func (m *Model) loadTab(idx int) {
	if idx < 0 || idx >= len(m.tabs) {
		return
	}
	st := m.tabs[idx]
	m.tabIdx = idx
	m.symbol = st.symbol
	m.loading = st.loading
	m.err = st.err
	m.startPrice = st.startPrice
	m.result = st.result
	m.mean = st.mean
	m.vol = st.vol
	m.hasData = st.hasData
	m.logReturns = st.logReturns
	m.skew = st.skew
	m.excessKurt = st.excessKurt
	m.sigma = st.sigma
	m.compare = st.compare
	m.hascomp = st.hascomp
	m.showcomp = st.showcomp
	m.convergence = st.convergence
	m.candles = st.candles
	m.backtest = st.backtest
	m.hastest = st.hastest
	m.showBT = st.showBT
	m.btRun = st.btRun
	if m.hasData && (st.days != m.days || st.numPaths != m.numPaths || st.simModel != m.simModel) {
		if st.days != m.days || st.numPaths != m.numPaths {
			m.hascomp = false
			m.showcomp = false
		}
		m.runSimulation()
	}
}

func (m *Model) runSimulation() {
	if !m.hasData {
		return
	}
	paths := internal.SimulateMonteCarlo(m.simModel, m.logReturns, m.startPrice, m.mean, m.vol, m.days, m.numPaths)
	finals := make([]float64, len(paths))
	for i, p := range paths {
		finals[i] = p[len(p)-1]
	}
	m.result = internal.AnalyzeResults(paths, m.startPrice)
	m.convergence = internal.ComputeConvergence(finals, m.startPrice, []int{250, 500, 1000, 2500, 5000, 10000})
	m.saveTab()
}

// 3. Init: runs once at startup, kicks off the fetch asynchronously
func (m Model) Init() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(m.tabs))
	for _, st := range m.tabs {
		cmds = append(cmds, fetchTab(st.symbol, m.rng, m.simModel, m.days, m.numPaths))
	}
	return tea.Batch(cmds...)
}

func (m Model) fetchAndSimulate() tea.Cmd {
	return fetchTab(m.symbol, m.rng, m.simModel, m.days, m.numPaths)
}

func fetchTab(sym, rng string, simModel internal.SimModel, days, numPaths int) tea.Cmd {
	return func() tea.Msg {
		res, err := internal.FetchHistory(sym, rng, "1d")
		if err != nil {
			return errMsg{sym: sym, err: err}
		}

		candles, err := internal.Norm(res)
		if err != nil {
			return errMsg{sym: sym, err: err}
		}

		vc := internal.ValidateCandle(candles)
		if len(vc) < 2 {
			return errMsg{sym: sym, err: fmt.Errorf("not enough valid candles: %d", len(vc))}
		}

		logret := internal.CalculateLogReturn(vc)
		mean := internal.CalculateMean(logret)
		vol := internal.CalculateVolatility(logret)
		sigma := internal.CalculateVariance(logret)
		skew, excesskurt := internal.CalculateDistributionStats(logret, mean, vol)
		startPrice := vc[len(vc)-1].Close

		paths := internal.SimulateMonteCarlo(simModel, logret, startPrice, mean, vol, days, numPaths)
		finals := make([]float64, len(paths))
		for i, p := range paths {
			finals[i] = p[len(p)-1]
		}
		result := internal.AnalyzeResults(paths, startPrice)
		conv := internal.ComputeConvergence(finals, startPrice, []int{250, 500, 1000, 2500, 5000, 10000})

		return dataLoadedMsg{
			sym:         sym,
			rng:         rng,
			startPrice:  startPrice,
			result:      result,
			convergence: conv,
			vol:         vol,
			mean:        mean,
			logReturns:  logret,
			candles:     vc,
			skew:        skew,
			excessKurt:  excesskurt,
			sigma:       sigma,
			days:        days,
			numPaths:    numPaths,
			simModel:    simModel,
		}
	}
}

func runbacktst(sym string, candles []internal.Candle, horizon int) tea.Cmd {
	return func() tea.Msg {
		// 120d train, active horizon, 10d step, 2000 paths
		res := internal.RunBacktest(candles, 120, horizon, 10, 2000)
		return backtestMsg{sym: sym, results: res}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case dataLoadedMsg:
		idx := m.findTab(msg.sym)
		if idx < 0 || msg.rng != m.rng {
			return m, nil
		}
		m.tabs[idx] = stk{
			symbol:      msg.sym,
			rng:         msg.rng,
			loading:     false,
			err:         nil,
			startPrice:  msg.startPrice,
			mean:        msg.mean,
			vol:         msg.vol,
			logReturns:  msg.logReturns,
			candles:     msg.candles,
			hasData:     true,
			result:      msg.result,
			convergence: msg.convergence,
			skew:        msg.skew,
			excessKurt:  msg.excessKurt,
			sigma:       msg.sigma,
			days:        msg.days,
			numPaths:    msg.numPaths,
			simModel:    msg.simModel,
		}
		if idx == m.tabIdx {
			m.loadTab(idx)
		}
		return m, nil

	case errMsg:
		idx := m.findTab(msg.sym)
		if idx < 0 {
			return m, nil
		}
		m.tabs[idx].loading = false
		m.tabs[idx].err = msg.err
		if idx == m.tabIdx {
			m.loadTab(idx)
		}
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

	case backtestMsg:
		idx := m.findTab(msg.sym)
		if idx < 0 || !m.tabs[idx].btRun {
			return m, nil
		}
		m.tabs[idx].backtest = msg.results
		m.tabs[idx].hastest = true
		m.tabs[idx].showBT = true
		m.tabs[idx].btRun = false
		if idx == m.tabIdx {
			m.loadTab(idx)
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
					m.saveTab()
					if idx := m.findTab(sym); idx >= 0 {
						m.loadTab(idx)
						return m, nil
					}
					m.tabs = append(m.tabs, stk{
						symbol:   sym,
						loading:  true,
						rng:      m.rng,
						days:     m.days,
						numPaths: m.numPaths,
						simModel: m.simModel,
					})
					m.loadTab(len(m.tabs) - 1)
					m.saveWL()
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

		case "m":
			switch m.simModel {
			case internal.ModelBootstrap:
				m.simModel = internal.ModelGBM
			case internal.ModelGBM:
				m.simModel = internal.ModelMerton
			case internal.ModelMerton:
				m.simModel = internal.ModelHeston
			case internal.ModelHeston:
				m.simModel = internal.ModelBootstrap
			}
			m.runSimulation()
			return m, nil

		case "tab":
			if len(m.tabs) > 1 {
				m.saveTab()
				next := (m.tabIdx + 1) % len(m.tabs)
				m.loadTab(next)
			}
			return m, nil

		case "shift+tab":
			if len(m.tabs) > 1 {
				m.saveTab()
				prev := (m.tabIdx - 1 + len(m.tabs)) % len(m.tabs)
				m.loadTab(prev)
			}
			return m, nil

		case "x":
			if len(m.tabs) > 1 {
				m.tabs = append(m.tabs[:m.tabIdx], m.tabs[m.tabIdx+1:]...)
				if m.tabIdx >= len(m.tabs) {
					m.tabIdx = len(m.tabs) - 1
				}
				m.loadTab(m.tabIdx)
				m.saveWL()
			}
			return m, nil

		case "t":
			curIdx := slices.Index(ranges, m.rng)
			m.rng = ranges[(curIdx+1)%len(ranges)]
			m.saveWL()
			cmds := make([]tea.Cmd, 0, len(m.tabs))
			for i := range m.tabs {
				m.tabs[i].loading = true
				m.tabs[i].err = nil
				m.tabs[i].rng = m.rng
				m.tabs[i].hascomp = false
				m.tabs[i].showcomp = false
				m.tabs[i].hastest = false
				m.tabs[i].showBT = false
				m.tabs[i].btRun = false
				cmds = append(cmds, fetchTab(m.tabs[i].symbol, m.rng, m.simModel, m.days, m.numPaths))
			}
			m.loadTab(m.tabIdx)
			return m, tea.Batch(cmds...)

		case "v":
			if !m.hasData {
				return m, nil
			}
			m.showConv = !m.showConv
			return m, nil

		case "c":
			if !m.hasData {
				return m, nil
			}
			if m.hascomp {
				m.showcomp = !m.showcomp
				m.saveTab()
				return m, nil
			}
			m.compare = internal.CompareModels(m.logReturns, m.startPrice, m.mean, m.vol, m.days, m.numPaths)
			m.hascomp = true
			m.showcomp = true
			m.saveTab()
			return m, nil

		case "b":
			if !m.hasData || m.btRun {
				return m, nil
			}
			if m.hastest && m.backtest.Horizon == m.days {
				m.showBT = !m.showBT
				m.saveTab()
				return m, nil
			}
			m.btRun = true
			m.saveTab()
			return m, runbacktst(m.symbol, m.candles, m.days)
		}
	}
	return m, nil
}

func (m Model) modelName() string {
	switch m.simModel {
	case internal.ModelBootstrap:
		return "Bootstrap"
	case internal.ModelMerton:
		return "Merton"
	case internal.ModelHeston:
		return "Heston"
	default:
		return "GBM"
	}
}

// 5. View: turns current state into a string
func (m Model) View() string {
	accent := lipgloss.Color("63")
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	lbl := lipgloss.NewStyle().Foreground(lipgloss.Color("248"))
	val := lipgloss.NewStyle().Foreground(lipgloss.Color("255")).Bold(true)
	ok := lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)
	bad := lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Bold(true)
	mid := lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	key := lipgloss.NewStyle().Foreground(accent).Bold(true)
	sec := lipgloss.NewStyle().Foreground(accent).Bold(true)
	pill := lipgloss.NewStyle().
		Foreground(lipgloss.Color("255")).
		Background(accent).
		Bold(true).
		Padding(0, 1)
	chip := lipgloss.NewStyle().
		Foreground(lipgloss.Color("252")).
		Background(lipgloss.Color("237")).
		Padding(0, 1)

	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(1, 2)
	acard := card.BorderForeground(accent)

	// tab bar
	var tabItems []string
	for i, st := range m.tabs {
		name := st.symbol
		if st.loading || st.btRun {
			name += "…"
		} else if st.err != nil {
			name += "!"
		}
		if i == m.tabIdx {
			tabItems = append(tabItems, pill.Render("▸ "+name))
		} else {
			if st.err != nil {
				tabItems = append(tabItems, chip.Foreground(lipgloss.Color("203")).Render(name))
			} else {
				tabItems = append(tabItems, chip.Render(name))
			}
		}
	}
	if len(m.tabs) == 1 {
		tabItems = append(tabItems, dim.Render("  [/] add stock"))
	} else {
		tabItems = append(tabItems, dim.Render("  [tab] switch"))
	}
	tabBar := strings.Join(tabItems, " ")

	// header bar
	btChip := ""
	if m.btRun {
		btChip = " " + mid.Render("backtesting...")
	}
	hdr := lipgloss.JoinHorizontal(
		lipgloss.Center,
		pill.Render("STOCHX"),
		"  ",
		val.Render(m.symbol),
		"  ",
		chip.Render(m.modelName()),
		" ",
		chip.Render(m.rng),
		"  ",
		dim.Render("Start "),
		val.Render(fmt.Sprintf("%.2f", m.startPrice)),
		dim.Render("  ·  Horizon "),
		val.Render(fmt.Sprintf("%dd", m.days)),
		dim.Render("  ·  Paths "),
		val.Render(fmt.Sprintf("%d", m.numPaths)),
		btChip,
	)

	// search box
	srchBorder := lipgloss.Color("240")
	if m.input.Focused() {
		srchBorder = accent
	}
	searchBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(srchBorder).
		Padding(0, 1).
		Render(dim.Render("Search ") + m.input.View())

	// search dropdown
	var dropdown string
	if m.input.Focused() && len(m.searchResults) > 0 {
		normal := lipgloss.NewStyle().Padding(0, 1)
		selected := lipgloss.NewStyle().
			Padding(0, 1).
			Foreground(lipgloss.Color("255")).
			Background(accent).
			Bold(true)

		var b strings.Builder
		for i, r := range m.searchResults {
			exch := fmt.Sprintf("[%s]", r.Exchange)
			if i == m.selectedIdex {
				line := fmt.Sprintf("▸ %-14s  %-28s  %s", r.Symbol, r.Name, exch)
				b.WriteString(selected.Render(line))
			} else {
				line := "  " + fmt.Sprintf("%-14s  ", r.Symbol) +
					dim.Render(fmt.Sprintf("%-28s  %s", r.Name, exch))
				b.WriteString(normal.Render(line))
			}
			if i < len(m.searchResults)-1 {
				b.WriteByte('\n')
			}
		}

		dropStyle := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accent).
			Padding(0, 0)
		dropdown = dropStyle.Render(b.String())
	}

	// footer with [b] backtest & [tab] switch
	compareLabel := "compare"
	if m.showcomp {
		compareLabel = "collapse"
	}
	btLabel := "backtest"
	if m.btRun {
		btLabel = "running..."
	} else if m.hastest && m.showBT {
		btLabel = "hide bt"
	}
	convLabel := "conv"
	if m.showConv {
		convLabel = "hide conv"
	}
	sep := dim.Render("  ·  ")
	foot1 := strings.Join([]string{
		key.Render("[/]") + dim.Render(" add/search"),
		key.Render("[tab]") + dim.Render(" switch"),
		key.Render("[x]") + dim.Render(" close"),
		key.Render("[←/→]") + dim.Render(" days"),
		key.Render("[↑/↓]") + dim.Render(" paths"),
	}, sep)
	foot2 := strings.Join([]string{
		key.Render("[r]") + dim.Render(" re-run"),
		key.Render("[t]") + dim.Render(" "+m.rng),
		key.Render("[m]") + dim.Render(" models"),
		key.Render("[v]") + dim.Render(" "+convLabel),
		key.Render("[c]") + dim.Render(" "+compareLabel),
		key.Render("[b]") + dim.Render(" "+btLabel),
		key.Render("[q]") + dim.Render(" quit"),
	}, sep)
	footerStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("238")).
		Padding(0, 1)
	footer := footerStyle.Render(foot1 + "\n" + foot2)

	// loading / error states (keep tab bar & search usable)
	if m.err != nil {
		errBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("203")).
			Padding(1, 2).
			Render(bad.Render("Error — "+m.symbol) + "\n\n" + m.err.Error())
		secs := []string{hdr, tabBar, searchBox}
		if dropdown != "" {
			secs = append(secs, dropdown)
		}
		secs = append(secs, errBox, footer)
		return lipgloss.JoinVertical(lipgloss.Left, secs...)
	}
	if m.loading {
		loadBox := acard.Render(
			val.Render(fmt.Sprintf("Loading %s...", m.symbol)) + "\n\n" +
				dim.Render(fmt.Sprintf("Horizon: %d days  ·  Paths: %d", m.days, m.numPaths)),
		)
		secs := []string{hdr, tabBar, searchBox}
		if dropdown != "" {
			secs = append(secs, dropdown)
		}
		secs = append(secs, loadBox, footer)
		return lipgloss.JoinVertical(lipgloss.Left, secs...)
	}

	// metrics card (21 lines to match histogram card)
	row := func(name, num string, st lipgloss.Style) string {
		return lbl.Render(fmt.Sprintf("%-16s", name)) + st.Render(fmt.Sprintf("%10s", num))
	}
	var expRet float64
	if m.startPrice > 0 {
		expRet = (m.result.Mean - m.startPrice) / m.startPrice * 100
	}
	expSt := ok
	if expRet < 0 {
		expSt = bad
	}
	var loss10 float64
	if len(m.result.FinalPrice) > 0 && m.startPrice > 0 {
		cut := m.startPrice * 0.90
		cnt := 0
		for _, p := range m.result.FinalPrice {
			if p < cut {
				cnt++
			}
		}
		loss10 = float64(cnt) / float64(len(m.result.FinalPrice)) * 100
	}
	var annVol, sharpe float64
	if len(m.logReturns) >= 2 {
		annVol = internal.AnnualVolatility(m.logReturns) * 100
	}
	if m.vol > 0 {
		sharpe = (m.mean / m.vol) * math.Sqrt(252)
	}
	sharpeSt := val
	if sharpe >= 1 {
		sharpeSt = ok
	} else if sharpe < 0 {
		sharpeSt = bad
	}
	met := strings.Join([]string{
		sec.Render("Forecast"),
		row("Mean", fmt.Sprintf("%.2f", m.result.Mean), val),
		row("Median", fmt.Sprintf("%.2f", m.result.Median), val),
		row("Exp Return", fmt.Sprintf("%+.2f%%", expRet), expSt),
		row("P5 (downside)", fmt.Sprintf("%.2f", m.result.P5), bad),
		row("P95 (upside)", fmt.Sprintf("%.2f", m.result.P95), ok),
		row("Profit Prob", fmt.Sprintf("%.1f%%", m.result.ProfitProbability*100), ok),
		"",
		sec.Render("Risk"),
		row("VaR 95%", fmt.Sprintf("%.2f", m.result.VaR95), bad),
		row("VaR 99%", fmt.Sprintf("%.2f", m.result.VaR99), bad),
		row("CVaR 95%", fmt.Sprintf("%.2f", m.result.CVaR95), bad),
		row("P(loss > 10%)", fmt.Sprintf("%.1f%%", loss10), bad),
		row("Avg Max DD", fmt.Sprintf("%.1f%%", m.result.AvgMaxDrawdown*100), mid),
		row("P95 Max DD", fmt.Sprintf("%.1f%%", m.result.P95MaxDrawdown*100), bad),
		"",
		sec.Render("Distribution"),
		row("Annual Vol", fmt.Sprintf("%.1f%%", annVol), mid),
		row("Sharpe (ann.)", fmt.Sprintf("%.2f", sharpe), sharpeSt),
		row("Skewness", fmt.Sprintf("%.2f", m.skew), val),
		row("Excess Kurtosis", fmt.Sprintf("%.2f", m.excessKurt), val),
	}, "\n")
	metricsBox := acard.Render(met)

	// histogram card (21 lines: title + subtitle + blank + 18 bins)
	histText := renderHistogram(m.result.FinalPrice, 18, 24, m.startPrice)
	histHdr := sec.Render("Final Price Distribution") + "\n" +
		dim.Render(fmt.Sprintf("start %.2f  ·  ", m.startPrice)) +
		bad.Render("■") + dim.Render(" < start  ") +
		ok.Render("■") + dim.Render(" ≥ start") + "\n\n"
	histbox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(1, 2)
	hist := histbox.Render(histHdr + histText)

	sections := []string{hdr, tabBar, searchBox}
	if dropdown != "" {
		sections = append(sections, dropdown)
	}
	content := lipgloss.JoinHorizontal(lipgloss.Top, metricsBox, " ", hist)
	sections = append(sections, content)
	if m.showConv && len(m.convergence) > 0 {
		convbox := card.Render(sec.Render("Monte Carlo Convergence") + "\n\n" + formatConvergence(m.convergence))
		sections = append(sections, convbox)
	}
	if m.hascomp && m.showcomp {
		compbox := card.Render(sec.Render("Model Comparison") + "\n\n" + forcomp(m.compare, m.simModel))
		sections = append(sections, compbox)
	}
	if m.hastest && m.showBT {
		btHor := m.backtest.Horizon
		if btHor == 0 {
			btHor = m.days
		}
		btbox := card.Render(sec.Render("Backtest Results") + "  " +
			dim.Render(fmt.Sprintf("(%d windows · %dd horizon · 120d train)", m.backtest.Windows, btHor)) +
			"\n\n" + formtest(m.backtest))
		sections = append(sections, btbox)
	}
	sections = append(sections, footer)
	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func renderHistogram(prices []float64, numBins, maxBarWidth int, startPrice float64) string {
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

	up := lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	dn := lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	axis := lipgloss.NewStyle().Foreground(lipgloss.Color("238"))

	var b strings.Builder
	for i, count := range bins {
		low := minVal + float64(i)*binWidth
		midPrice := low + 0.5*binWidth
		barLen := int(float64(count) / float64(maxCount) * float64(maxBarWidth))
		bar := strings.Repeat("█", barLen)
		pad := strings.Repeat(" ", maxBarWidth-barLen)
		barClr := up
		if midPrice < startPrice {
			barClr = dn
		}
		fmt.Fprintf(&b, "%s %s %s%s %s\n",
			dim.Render(fmt.Sprintf("%7.2f", low)),
			axis.Render("│"),
			barClr.Render(bar),
			pad,
			dim.Render(fmt.Sprintf("(%d)", count)),
		)
	}

	return strings.TrimSuffix(b.String(), "\n")
}

func forcomp(c internal.ModelComp, active internal.SimModel) string {
	hdr := lipgloss.NewStyle().Foreground(lipgloss.Color("248")).Bold(true)
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	ok := lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	cur := lipgloss.NewStyle().Foreground(lipgloss.Color("63")).Bold(true)

	row := func(name string, mod internal.SimModel, r internal.SimulationResult) string {
		mark := "  "
		nameTxt := fmt.Sprintf("%-10s", name)
		if mod == active {
			mark = cur.Render("▸ ")
			nameTxt = cur.Render(nameTxt)
		}
		profTxt := ok.Render(fmt.Sprintf("%8.1f%%", r.ProfitProbability*100))
		return fmt.Sprintf(
			"%s%s %10.2f %10.2f %10.2f %10.2f %9.1f%% %s",
			mark,
			nameTxt,
			r.Mean,
			r.VaR95,
			r.VaR99,
			r.CVaR95,
			r.P95MaxDrawdown*100,
			profTxt,
		)
	}

	return fmt.Sprintf(
		"%s\n%s\n%s\n%s\n%s\n%s",
		hdr.Render(fmt.Sprintf("  %-10s %10s %10s %10s %10s %10s %9s", "Model", "Mean", "VaR95", "VaR99", "CVaR95", "P95 DD", "Profit%")),
		dim.Render(strings.Repeat("─", 77)),
		row("GBM", internal.ModelGBM, c.GBM),
		row("Bootstrap", internal.ModelBootstrap, c.Bootstrap),
		row("Merton", internal.ModelMerton, c.Merton),
		row("Heston", internal.ModelHeston, c.Heston),
	)
}

func formatConvergence(pts []internal.ConvPoint) string {
	if len(pts) == 0 {
		return ""
	}
	hdr := lipgloss.NewStyle().Foreground(lipgloss.Color("248")).Bold(true)
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	ok := lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	var b strings.Builder
	b.WriteString(hdr.Render(fmt.Sprintf("%-7s %10s %10s %9s", "Paths", "Mean", "±95% CI", "Profit%")) + "\n")
	b.WriteString(dim.Render(strings.Repeat("─", 40)) + "\n")
	for _, pt := range pts {
		b.WriteString(fmt.Sprintf("%-7d %10.2f %10.2f %s\n",
			pt.Paths, pt.Mean, pt.CI95HalfWidth, ok.Render(fmt.Sprintf("%8.1f%%", pt.ProfitProbability*100))))
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func formtest(bt internal.BacktestResult) string {
	if bt.Windows == 0 {
		need := 120 + bt.Horizon
		return lipgloss.NewStyle().Foreground(lipgloss.Color("214")).
			Render(fmt.Sprintf("Not enough candle history for backtest (need %d+ candles). Try [t] for a longer range.", need))
	}

	hdr := lipgloss.NewStyle().Foreground(lipgloss.Color("248")).Bold(true)
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	hint := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	ok := lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	mid := lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	bad := lipgloss.NewStyle().Foreground(lipgloss.Color("203"))

	covSt := func(v float64) lipgloss.Style {
		switch {
		case v >= 0.80 && v <= 0.98:
			return ok
		case v >= 0.70:
			return mid
		default:
			return bad
		}
	}
	excSt := func(v float64) lipgloss.Style {
		switch {
		case v >= 0.02 && v <= 0.08:
			return ok
		case v <= 0.12:
			return mid
		default:
			return bad
		}
	}

	row := func(name string, s internal.MtestStats) string {
		covTxt := fmt.Sprintf("%5.1f%% (%d/%d)", s.CoverageRate*100, s.Hits, s.Windows)
		excTxt := fmt.Sprintf("%5.1f%% (%d/%d)", s.VaR95ExceedRate*100, s.Exceeds, s.Windows)
		cov := covSt(s.CoverageRate).Render(fmt.Sprintf("%15s", covTxt))
		exc := excSt(s.VaR95ExceedRate).Render(fmt.Sprintf("%15s", excTxt))
		return fmt.Sprintf("%-10s %s %s", name, cov, exc)
	}
	return fmt.Sprintf(
		"%s\n%s\n%s\n%s\n%s\n%s\n\n%s",
		hdr.Render(fmt.Sprintf("%-10s %15s %15s", "Model", "P5-P95 Cov", "VaR95 Exc")),
		dim.Render(strings.Repeat("─", 42)),
		row("GBM", bt.GBM),
		row("Bootstrap", bt.Bootstrap),
		row("Merton", bt.Merton),
		row("Heston", bt.Heston),
		hint.Render("Target: ~90% P5–P95 coverage  ·  ~5% VaR95 exceed"),
	)
}
