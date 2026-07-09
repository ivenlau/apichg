package tui

import (
	"fmt"
	"strings"
	"time"

	"apichg/internal/agent"
	"apichg/internal/store"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Route represents the current view/page.
type Route int

const (
	RouteHome Route = iota
	RouteProviderList
	RouteProviderDetail
)

// Focus represents which area has keyboard focus.
type Focus int

const (
	FocusContent Focus = iota
	FocusInput
	FocusModal
)

// Model is the top-level Bubble Tea model for the apichg TUI.
type Model struct {
	// Core state
	store        *store.Store
	registry     *agent.Registry
	currentAgent string
	route        Route
	focus        Focus
	width        int
	height       int

	// Home dashboard state
	homeAgentIndex int // selected agent card in dashboard

	// Provider list state
	providerListIndex int
	providers         []store.Provider
	searchQuery       string
	searchMode        bool

	// Provider detail state (form)
	editProvider    *store.Provider
	formFields      []textinput.Model
	formFocusIndex  int
	isNewProvider   bool
	formModelIndex  int    // selected model index when in model focus
	formInModels    bool   // whether focus is on the model list
	formStaticCount int    // number of static form fields (4 or 5, varies by agent)

	// Modal state
	showConfirm      bool
	confirmMessage   string
	confirmTarget    string
	pendingSwitch    string // provider ID to switch to after confirm
	showHelp         bool   // help overlay

	// Switch modal state
	showSwitchModal       bool
	switchModalIndex      int
	switchModalAgent      string // which agent we're switching for
	switchModalProviders  []store.Provider // providers for the selected agent

	// Toast state
	toastMessage string
	toastType    string

	// Current provider
	currentProviderID string

	// Agent config cache
	agentConfig *store.AgentConfig
}

// NewModel creates the root TUI model.
func NewModel(s *store.Store, r *agent.Registry) Model {
	return Model{
		store:        s,
		registry:     r,
		currentAgent: r.DefaultAgent(),
		route:        RouteHome,
		focus:        FocusContent,
	}
}

// Init is the first command run by Bubble Tea.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.loadData(),
		tea.EnterAltScreen,
		tea.EnableMouseCellMotion,
	)
}

func (m Model) loadData() tea.Cmd {
	return func() tea.Msg {
		providers, err := m.store.ListProviders(m.currentAgent)
		if err != nil {
			return errMsg{err}
		}
		currentID, _ := m.store.GetCurrentProviderID(m.currentAgent)
		var agentCfg *store.AgentConfig
		if currentID != "" {
			cfg, err := m.store.GetAgentConfig(currentID, m.currentAgent)
			if err == nil {
				agentCfg = cfg
			}
		}
		return dataLoadedMsg{
			providers:     providers,
			currentID:     currentID,
			agentConfig:   agentCfg,
		}
	}
}

func (m Model) importCurrentConfig() tea.Cmd {
	return func() tea.Msg {
		adapter := m.registry.Get(m.currentAgent)
		if adapter == nil || !adapter.IsInitialized() {
			return importConfigMsg{
				err: fmt.Errorf("%s config file not found", m.currentAgent),
			}
		}
		cfg, err := adapter.ReadConfig()
		if err != nil {
			return importConfigMsg{err: err}
		}
		return importConfigMsg{cfg: cfg}
	}
}

// ─── Messages ──────────────────────────────────────────────────────────────

type dataLoadedMsg struct {
	providers   []store.Provider
	currentID   string
	agentConfig *store.AgentConfig
}

type errMsg struct{ error }

type toastMsg struct {
	message string
	typ     string
}

type switchProviderMsg struct {
	providerID string
}

type providerSavedMsg struct {
	provider store.Provider
}

type clearToastMsg struct {}

type importConfigMsg struct {
	cfg store.AgentConfig
	err error
}

// ─── Update ────────────────────────────────────────────────────────────────

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		// Global keys that work everywhere
		switch msg.String() {
		case "ctrl+c", "ctrl+d":
			return m, tea.Quit
		case "q":
			if !m.searchMode && m.focus != FocusInput && m.focus != FocusModal {
				return m, tea.Quit
			}
		case "tab":
			if m.focus != FocusInput && m.focus != FocusModal && !m.searchMode && !m.showSwitchModal {
				if m.route == RouteHome {
					// Home: cycle through agent cards
					agentCount := len(m.registry.List())
					m.homeAgentIndex = (m.homeAgentIndex + 1) % agentCount
					return m, nil
				} else {
					// Other pages: switch current agent
					m.currentAgent = m.registry.NextAgent(m.currentAgent)
					cmds = append(cmds, m.loadData())
					return m, tea.Batch(cmds...)
				}
			}
		case "esc":
			if m.searchMode {
				m.searchMode = false
				m.searchQuery = ""
				return m, nil
			}
			if m.showConfirm {
				m.showConfirm = false
				m.pendingSwitch = ""
				return m, nil
			}
			if m.showSwitchModal {
				m.showSwitchModal = false
				return m, nil
			}
			if m.showHelp {
				m.showHelp = false
				return m, nil
			}
			// Unified back: ProviderDetail → ProviderList → Home
			switch m.route {
			case RouteProviderDetail:
				m.route = RouteProviderList
				m.focus = FocusContent
				m.editProvider = nil
				return m, nil
			case RouteProviderList:
				m.route = RouteHome
				m.focus = FocusContent
				return m, nil
			}
		case "?":
			m.showHelp = !m.showHelp
			return m, nil
		case "/":
			if m.route == RouteProviderList && m.focus != FocusInput && m.focus != FocusModal {
				m.searchMode = true
				m.searchQuery = ""
				return m, nil
			}
		}

		// Search mode key handling
		if m.searchMode {
			return m.handleSearchKeys(msg)
		}

		// Modal key handling
		if m.showConfirm {
			return m.handleConfirmKeys(msg)
		}
		if m.showSwitchModal {
			return m.handleSwitchModalKeys(msg)
		}

		// Route to focus-appropriate handler
		switch m.focus {
		case FocusContent:
			return m.handleContentKeys(msg)
		case FocusInput:
			return m.handleFormKeys(msg)
		}

	case dataLoadedMsg:
		m.providers = msg.providers
		m.currentProviderID = msg.currentID
		m.agentConfig = msg.agentConfig
		return m, nil

	case toastMsg:
		m.toastMessage = msg.message
		m.toastType = msg.typ
		// Auto-hide after 3 seconds (tea.Tick returns a TickMsg after duration)
		tickCmd := tea.Tick(3*time.Second, func(t time.Time) tea.Msg {
			return clearToastMsg{}
		})
		return m, tickCmd

	case switchProviderMsg:
		return m.handleProviderSwitch(msg.providerID)

	case providerSavedMsg:
		m.toastMessage = fmt.Sprintf("Provider '%s' saved", msg.provider.Name)
		m.toastType = "success"
		m.route = RouteProviderList
		m.focus = FocusContent
		m.editProvider = nil
		m.formInModels = false
		// Auto-hide after 3 seconds
		tickCmd := tea.Tick(3*time.Second, func(t time.Time) tea.Msg {
			return clearToastMsg{}
		})
		cmds = append(cmds, m.loadData(), tickCmd)
		return m, tea.Batch(cmds...)

	case clearToastMsg:
		m.toastMessage = ""
		m.toastType = ""
		return m, nil

	case importConfigMsg:
		if msg.err != nil {
			return m, func() tea.Msg {
				return toastMsg{message: fmt.Sprintf("Import failed: %v", msg.err), typ: "error"}
			}
		}
		cfg := msg.cfg
		cfg.Enabled = true
		cfg.AgentID = m.currentAgent
		if m.currentProviderID != "" {
			// Update current provider's agent config
			p, err := m.store.GetProvider(m.currentProviderID)
			if err == nil {
				p.Agents = []store.AgentConfig{cfg}
				m.store.UpdateProvider(p)
			}
		} else {
			// No current provider — create a new one for this agent
			p := &store.Provider{
				AgentID:     m.currentAgent,
				Name:        "imported",
				Description: fmt.Sprintf("Imported from %s config", m.registry.Get(m.currentAgent).Name()),
				Agents:      []store.AgentConfig{cfg},
			}
			m.store.CreateProvider(p)
			m.store.SetCurrentProvider(m.currentAgent, p.ID)
			m.currentProviderID = p.ID
		}
		cmds := append(cmds, m.loadData())
		cmds = append(cmds, func() tea.Msg {
			return toastMsg{
				message: fmt.Sprintf("Imported %s config", m.registry.Get(m.currentAgent).Name()),
				typ:     "success",
			}
		})
		return m, tea.Batch(cmds...)

	case errMsg:
		m.toastMessage = fmt.Sprintf("Error: %v", msg.error)
		m.toastType = "error"
		return m, nil
	}

	return m, tea.Batch(cmds...)
}

func (m Model) handleContentKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch m.route {
	case RouteHome:
		agentCount := len(m.registry.List())
		switch msg.String() {
		case "up", "k":
			m.homeAgentIndex--
			if m.homeAgentIndex < 0 {
				m.homeAgentIndex = agentCount - 1
			}
		case "down", "j":
			m.homeAgentIndex++
			if m.homeAgentIndex >= agentCount {
				m.homeAgentIndex = 0
			}
		case "enter":
			// Navigate to Provider Management for the selected agent
			m.currentAgent = m.registry.List()[m.homeAgentIndex]
			m.route = RouteProviderList
			m.focus = FocusContent
			m.providerListIndex = 0
			cmds = append(cmds, m.loadData())
			return m, tea.Batch(cmds...)
		case "s":
			// Open switch provider modal for the selected agent
			agentID := m.registry.List()[m.homeAgentIndex]
			providers, err := m.store.ListProviders(agentID)
			if err == nil && len(providers) > 0 {
				m.showSwitchModal = true
				m.switchModalAgent = agentID
				m.switchModalProviders = providers
				m.switchModalIndex = 0
			}
		}

	case RouteProviderList:
		switch msg.String() {
		case "up", "k":
			m.providerListIndex--
			if m.providerListIndex < 0 {
				m.providerListIndex = len(m.providers) - 1
			}
		case "down", "j":
			m.providerListIndex++
			if m.providerListIndex >= len(m.providers) {
				m.providerListIndex = 0
			}
		case "enter":
			if len(m.providers) > 0 {
				return m.confirmSwitch(m.providers[m.providerListIndex].ID)
			}
		case "e":
			if len(m.providers) > 0 {
				p, err := m.store.GetProvider(m.providers[m.providerListIndex].ID)
				if err == nil {
					m.editProvider = p
					m.isNewProvider = false
					m.initForm()
					m.route = RouteProviderDetail
					m.focus = FocusInput
				}
			}
		case "n":
			adapter := m.registry.Get(m.currentAgent)
			m.editProvider = &store.Provider{
				AgentID: m.currentAgent,
				Agents: []store.AgentConfig{
					{
						AgentID: m.currentAgent,
						Enabled: true,
						Models:  makeDefaultModels(adapter),
					},
				},
			}
			m.isNewProvider = true
			m.initForm()
			m.route = RouteProviderDetail
			m.focus = FocusInput
		case "d":
			if len(m.providers) > 0 {
				pid := m.providers[m.providerListIndex].ID
				m.store.DeleteProvider(pid)
				cmds := []tea.Cmd{m.loadData()}
				return m, tea.Batch(cmds...)
			}
		case "i":
			// Import current agent config from file
			return m, m.importCurrentConfig()
		case "c":
			if len(m.providers) > 0 {
				// Clone provider
				p, err := m.store.GetProvider(m.providers[m.providerListIndex].ID)
				if err == nil {
					p.ID = ""
					p.Name = p.Name + " (copy)"
					m.editProvider = p
					m.isNewProvider = true
					m.initForm()
					// Update form field for name
					m.formFields[0].SetValue(p.Name)
					m.route = RouteProviderDetail
					m.focus = FocusInput
				}
			}
		}
	}
	return m, tea.Batch(cmds...)
}

func (m Model) handleSearchKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.searchMode = false
		m.searchQuery = ""
	case "backspace":
		if len(m.searchQuery) > 0 {
			m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
		}
	default:
		if len(msg.String()) == 1 {
			m.searchQuery += msg.String()
		}
	}
	return m, nil
}

func (m Model) handleConfirmKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y", "enter":
		m.showConfirm = false
		pid := m.pendingSwitch
		m.pendingSwitch = ""
		return m, func() tea.Msg { return switchProviderMsg{providerID: pid} }
	case "n", "N", "esc":
		m.showConfirm = false
		m.pendingSwitch = ""
	}
	return m, nil
}

func (m Model) handleSwitchModalKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "s":
		m.showSwitchModal = false
	case "up", "k":
		m.switchModalIndex--
		if m.switchModalIndex < 0 {
			m.switchModalIndex = len(m.switchModalProviders) - 1
		}
	case "down", "j":
		m.switchModalIndex++
		if m.switchModalIndex >= len(m.switchModalProviders) {
			m.switchModalIndex = 0
		}
	case "enter":
		if len(m.switchModalProviders) > 0 && m.switchModalIndex < len(m.switchModalProviders) {
			pid := m.switchModalProviders[m.switchModalIndex].ID
			m.showSwitchModal = false
			m.currentAgent = m.switchModalAgent
			return m, func() tea.Msg { return switchProviderMsg{providerID: pid} }
		}
	}
	return m, nil
}

func (m Model) handleProviderSwitch(providerID string) (tea.Model, tea.Cmd) {
	m.store.SetCurrentProvider(m.currentAgent, providerID)
	m.currentProviderID = providerID

	// Apply to agent
	adapter := m.registry.Get(m.currentAgent)
	p, err := m.store.GetProvider(providerID)
	if err != nil {
		return m, func() tea.Msg {
			return toastMsg{message: fmt.Sprintf("Error: %v", err), typ: "error"}
		}
	}

	for _, cfg := range p.Agents {
		if cfg.AgentID == m.currentAgent {
			if adapter != nil && adapter.IsInitialized() {
				adapter.Apply(cfg)
			}
			m.agentConfig = &cfg
			break
		}
	}

	cmds := []tea.Cmd{m.loadData()}
	toast := func() tea.Msg {
		return toastMsg{
			message: fmt.Sprintf("Switched to provider: %s", p.Name),
			typ:     "success",
		}
	}
	cmds = append(cmds, toast)
	return m, tea.Batch(cmds...)
}

func (m Model) confirmSwitch(providerID string) (tea.Model, tea.Cmd) {
	p, err := m.store.GetProvider(providerID)
	if err != nil {
		return m, nil
	}
	m.showConfirm = true
	m.pendingSwitch = providerID
	m.confirmTarget = p.Name
	m.confirmMessage = fmt.Sprintf(
		"Switch provider to '%s'?\nThis will update %s config.",
		p.Name, m.registry.Get(m.currentAgent).Name(),
	)
	return m, nil
}

// ─── View ──────────────────────────────────────────────────────────────────

func (m Model) View() string {
	if m.width < 60 || m.height < 15 {
		return "Window too small. Please resize to at least 60x15."
	}

	// Use selected agent's accent on Home page, current agent's accent on other pages
	accent := GetAgentAccent(m.currentAgent)
	if m.route == RouteHome {
		agentID := m.registry.List()[m.homeAgentIndex]
		accent = GetAgentAccent(agentID)
	}
	header := m.renderHeader(accent)
	footer := m.renderFooter(accent)

	// Toast line (1 line high, right-aligned)
	toastLine := ""
	if m.toastMessage != "" {
		toast := ToastStyle(m.toastType).Render("  " + m.toastMessage + "  ")
		toastLine = lipgloss.Place(m.width, 1, lipgloss.Right, lipgloss.Center, toast)
	}
	toastHeight := 1

	// Constrain content height so footer stays visible
	headerHeight := lipgloss.Height(header)
	footerHeight := lipgloss.Height(footer)
	contentHeight := m.height - headerHeight - footerHeight - toastHeight
	if contentHeight < 1 {
		contentHeight = 1
	}

	content := lipgloss.NewStyle().Height(contentHeight).Render(m.renderContent(accent))

	// Layout: header + content + toast + footer
	view := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		content,
		toastLine,
		footer,
	)

	// Overlay modal / help
	if m.showHelp {
		help := m.renderHelp(accent)
		view = lipgloss.Place(
			m.width, m.height,
			lipgloss.Center, lipgloss.Center,
			help,
			lipgloss.WithWhitespaceChars("░"),
		)
	} else if m.showConfirm {
		overlay := m.renderConfirm(accent)
		view = lipgloss.Place(
			m.width, m.height,
			lipgloss.Center, lipgloss.Center,
			overlay,
			lipgloss.WithWhitespaceChars("░"),
		)
	} else if m.showSwitchModal {
		overlay := m.renderSwitchModal()
		view = lipgloss.Place(
			m.width, m.height,
			lipgloss.Center, lipgloss.Center,
			overlay,
			lipgloss.WithWhitespaceChars("░"),
		)
	}

	return view
}

// ─── Component render helpers ──────────────────────────────────────────────

func (m Model) renderHeader(accent string) string {
	// Use selected agent on Home page, current agent on other pages
	agentID := m.currentAgent
	if m.route == RouteHome {
		agentID = m.registry.List()[m.homeAgentIndex]
	}

	agentName := m.registry.Get(agentID).Name()
	agentIcon := GetAgentIcon(agentID)

	// Get provider for the selected agent
	providerName := "none"
	providerID, _ := m.store.GetCurrentProviderID(agentID)
	if providerID != "" {
		if p, err := m.store.GetProvider(providerID); err == nil {
			providerName = p.Name
		}
	}

	left := AccentStyle(accent).Render(fmt.Sprintf(" %s %s │ %s", agentIcon, agentName, providerName))
	right := AccentStyle(accent).Render("[?] Help  [q] Quit ")

	spacer := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if spacer < 2 {
		spacer = 2
	}

	return HeaderStyle(accent).Width(m.width).Render(
		left + strings.Repeat(" ", spacer) + right,
	)
}

func (m Model) renderContent(accent string) string {
	switch m.route {
	case RouteHome:
		return m.renderHome(accent)
	case RouteProviderList:
		return m.renderProviderList(accent)
	case RouteProviderDetail:
		return m.renderProviderDetail(accent)
	default:
		return ""
	}
}

// maskKey masks an API key for display (first 4 + last 4).
func maskKey(key string) string {
	if key == "" {
		return "not set"
	}
	if len(key) > 12 {
		return key[:8] + "…" + key[len(key)-4:]
	}
	return key[:4] + "…"
}

// cardData holds pre-computed content for a dashboard card.
type cardData struct {
	title  string
	lines  []string
	accent string
	selected bool
	width  int
}

// renderHome renders the Home dashboard showing all agents in a responsive grid.
func (m Model) renderHome(accent string) string {
	agents := m.registry.List()
	agentCount := len(agents)

	// Calculate layout
	availableWidth := m.width // nav pane + padding
	cardMargin := 1                // margin between cards
	minCardWidth := 28             // minimum card width

	// How many cards per row?
	cardsPerRow := (availableWidth + cardMargin) / (minCardWidth + cardMargin)
	if cardsPerRow < 1 {
		cardsPerRow = 1
	}
	if cardsPerRow > agentCount {
		cardsPerRow = agentCount
	}

	// Actual card width
	cardWidth := (availableWidth - (cardsPerRow-1)*cardMargin) / cardsPerRow

	// ── First pass: build card data and find max content lines ──────
	var cardDataList []cardData
	maxLines := 0

	for i, agentID := range agents {
		adapter := m.registry.Get(agentID)
		agentAccent := GetAgentAccent(agentID)
		agentIcon := GetAgentIcon(agentID)

		// Get agent's own current provider
		agentProviderID, _ := m.store.GetCurrentProviderID(agentID)

		// Get agent config from its own current provider
		var cfg *store.AgentConfig
		if agentProviderID != "" {
			if c, err := m.store.GetAgentConfig(agentProviderID, agentID); err == nil {
				cfg = c
			}
		}

		// Build card content — one field per line
		var lines []string

		if adapter.IsInitialized() {
			providerName := "not configured"
			if agentProviderID != "" {
				if p, err := m.store.GetProvider(agentProviderID); err == nil {
					providerName = p.Name
				}
			}
			lines = append(lines, "Provider: "+DimStyle().Render(providerName))

			if cfg != nil {
				lines = append(lines, "API Key:  "+DimStyle().Render(maskKey(cfg.APIKey)))
				lines = append(lines, "Base URL: "+DimStyle().Render(cfg.BaseURL))

				defaultModel := "none"
				for _, mdl := range cfg.Models {
					if mdl.IsDefault && mdl.Enabled {
						defaultModel = mdl.ModelID
						break
					}
				}
				lines = append(lines, "Model:    "+AccentStyle(agentAccent).Render(defaultModel))

				status := SuccessStyle().Render("✓ Configured")
				if cfg.APIKey == "" {
					status = WarningStyle().Render("⚠ No API Key")
				}
				lines = append(lines, "Status:   "+status)
			} else {
				lines = append(lines, "Status:   "+WarningStyle().Render("⚠ No config"))
			}
		} else {
			lines = append(lines, DimStyle().Render("Not detected"))
		}

		if len(lines) > maxLines {
			maxLines = len(lines)
		}

		cardDataList = append(cardDataList, cardData{
			title:    AccentStyle(agentAccent).Render(fmt.Sprintf("%s %s", agentIcon, adapter.Name())),
			lines:    lines,
			accent:   agentAccent,
			selected: i == m.homeAgentIndex && m.focus == FocusContent,
			width:    cardWidth - 4, // -4 for border + padding
		})
	}

	// ── Second pass: calculate max visual lines (accounting for wrap) ─
	maxVisualLines := 0
	innerWidth := cardWidth - 6 // border(2) + padding(4) for lipgloss RoundedBorder + Padding(1,2)
	for _, cd := range cardDataList {
		visualLines := 1 // title line
		for _, line := range cd.lines {
			w := lipgloss.Width(line)
			if w <= 0 {
				visualLines++
			} else {
				visualLines += (w + innerWidth - 1) / innerWidth // ceil division
			}
		}
		if visualLines > maxVisualLines {
			maxVisualLines = visualLines
		}
	}

	// ── Third pass: pad content and render ─────────────────────────
	var cards []string
	for _, cd := range cardDataList {
		// Count current visual lines
		visualLines := 1 // title
		for _, line := range cd.lines {
			w := lipgloss.Width(line)
			if w <= 0 {
				visualLines++
			} else {
				visualLines += (w + innerWidth - 1) / innerWidth
			}
		}
		// Pad with empty lines
		padded := make([]string, len(cd.lines))
		copy(padded, cd.lines)
		for visualLines < maxVisualLines {
			padded = append(padded, "")
			visualLines++
		}

		cardContent := cd.title + "\n" + strings.Join(padded, "\n")
		card := CardStyle(cd.accent, cd.selected).Width(cd.width)
		cards = append(cards, card.Render(cardContent))
	}

	// Arrange cards into rows
	var rows []string
	for i := 0; i < len(cards); i += cardsPerRow {
		end := i + cardsPerRow
		if end > len(cards) {
			end = len(cards)
		}
		row := lipgloss.JoinHorizontal(lipgloss.Top, cards[i:end]...)
		rows = append(rows, row)
	}

	grid := lipgloss.JoinVertical(lipgloss.Left, rows...)

	// Build final view
	var sb strings.Builder
	sb.WriteString(TitleStyle().Render("◆  Agent Dashboard") + "\n\n")
	sb.WriteString(grid)

	return lipgloss.NewStyle().
		Padding(1, 2).
		Width(availableWidth + 4).
		Render(sb.String())
}

// renderProviderList renders the Provider management view
func (m Model) renderProviderList(accent string) string {
	var sb strings.Builder
	sb.WriteString(TitleStyle().Render(m.registry.Get(m.currentAgent).Name() + " — Provider Management") + "\n\n")

	// Search bar with style
	if m.searchMode {
		searchBar := AccentStyle(accent).Render("🔍  ") + BaseStyle().Render(m.searchQuery) + DimStyle().Render("_")
		searchBar += DimStyle().Render("    [ESC] cancel")
		sb.WriteString(CardStyle(accent, true).Render(searchBar))
		sb.WriteString("\n\n")
	}

	if len(m.providers) == 0 {
		sb.WriteString(DimStyle().Render("No providers yet.") + "\n")
		sb.WriteString(DimStyle().Render("[n] New  — Create your first provider"))
		return lipgloss.NewStyle().Padding(1, 2).Width(m.width).Render(sb.String())
	}

	// Filter providers by search
	filtered := m.providers
	if m.searchQuery != "" {
		filtered = nil
		for _, p := range m.providers {
			if strings.Contains(strings.ToLower(p.Name), strings.ToLower(m.searchQuery)) {
				filtered = append(filtered, p)
			}
		}
		if m.providerListIndex >= len(filtered) {
			m.providerListIndex = 0
		}
	}

	for i, p := range filtered {
		isSelected := i == m.providerListIndex && m.focus == FocusContent
		isCurrent := p.ID == m.currentProviderID

		// Row
		marker := "  "
		if isCurrent {
			marker = SuccessStyle().Render("● ")
		} else {
			marker = DimStyle().Render("○ ")
		}

		name := p.Name
		if isSelected {
			name = AccentStyle(accent).Render(name)
		} else {
			name = BaseStyle().Render(name)
		}

		if isCurrent {
		}

		row := marker + name + "\n"

		// Sub-info
		cfg, err := m.store.GetAgentConfig(p.ID, m.currentAgent)
		if err == nil && cfg.APIKey != "" {
			maskedKey := cfg.APIKey
			if len(cfg.APIKey) > 12 {
				maskedKey = cfg.APIKey[:8] + "…" + cfg.APIKey[len(cfg.APIKey)-4:]
			}
			row += DimStyle().Render("    API Key: " + maskedKey) + "\n"
			row += DimStyle().Render("    Base URL: " + cfg.BaseURL) + "\n"
		}

		if isSelected {
			row = SelectedRow(accent).Render(row)
		}

		sb.WriteString(row + "\n")
	}

	sb.WriteString(DimStyle().Render(fmt.Sprintf("\n%d providers", len(m.providers))))

	return lipgloss.NewStyle().Padding(1, 2).Width(m.width).Render(sb.String())
}

// renderProviderDetail renders the provider edit form
func (m Model) renderProviderDetail(accent string) string {
	if m.editProvider == nil {
		return DimStyle().Render("Loading...")
	}

	var sb strings.Builder
	title := "New Provider"
	if !m.isNewProvider {
		title = "Edit Provider: " + m.editProvider.Name
	}
	sb.WriteString(TitleStyle().Render(title) + "\n\n")

	// Form field labels — adapt to current agent
	var staticLabels []string
	if m.currentAgent == "claude" {
		staticLabels = []string{"Name:", "Description:", "API Key (ANTHROPIC_AUTH_TOKEN):", "API Token (ANTHROPIC_API_KEY):", "Base URL:"}
	} else {
		staticLabels = []string{"Name:", "Description:", "API Key:", "Base URL:"}
	}
	for i, field := range m.formFields {
		labelStyle := DimStyle()
		if i == m.formFocusIndex && m.focus == FocusInput {
			labelStyle = AccentStyle(accent)
		}

		var label string
		if i < len(staticLabels) {
			label = staticLabels[i]
		} else {
			// Model name fields — show env key with accent color
			midx := i - len(staticLabels)
			// Find the model
			for _, a := range m.editProvider.Agents {
				if a.AgentID == m.currentAgent && midx < len(a.Models) {
					mdl := a.Models[midx]
					label = AccentStyle(accent).Render(mdl.EnvKey + ":")
					break
				}
			}
		}
		sb.WriteString(labelStyle.Render(label))
		sb.WriteString(" " + field.View() + "\n\n")
	}

	return lipgloss.NewStyle().Padding(1, 2).Width(m.width).Render(sb.String())
}

// renderConfirm renders the confirm modal overlay
func (m Model) renderConfirm(accent string) string {
	content := TitleStyle().Render("Switch Provider") + "\n\n"
	content += DimStyle().Render(m.confirmMessage) + "\n\n"

	adapter := m.registry.Get(m.currentAgent)
	if adapter != nil {
		content += DimStyle().Render("Affected: "+adapter.ConfigPath()) + "\n"
	}
	content += "\n"
	content += ButtonStyle(accent).Render("[Y] Confirm") + "  "
	content += DimButtonStyle().Render("[N] Cancel")

	return OverlayStyle().Render(content)
}

// renderSwitchModal renders the provider switch list modal.
func (m Model) renderSwitchModal() string {
	agentName := m.registry.Get(m.switchModalAgent).Name()
	accent := GetAgentAccent(m.switchModalAgent)

	// Get current provider for the selected agent
	currentProviderID, _ := m.store.GetCurrentProviderID(m.switchModalAgent)

	var sb strings.Builder
	sb.WriteString(TitleStyle().Render(fmt.Sprintf("Switch %s Provider", agentName)) + "\n\n")

	for i, p := range m.switchModalProviders {
		isSelected := i == m.switchModalIndex
		isCurrent := p.ID == currentProviderID

		// Marker
		marker := "  "
		if isCurrent {
			marker = SuccessStyle().Render("● ")
		} else if isSelected {
			marker = AccentStyle(accent).Render("▸ ")
		} else {
			marker = DimStyle().Render("○ ")
		}

		// Provider name
		name := p.Name
		if isSelected {
			name = AccentStyle(accent).Render(name)
		} else {
			name = BaseStyle().Render(name)
		}

		// Model info
		modelInfo := ""
		if cfg, err := m.store.GetAgentConfig(p.ID, m.switchModalAgent); err == nil {
			for _, mdl := range cfg.Models {
				if mdl.IsDefault && mdl.Enabled {
					modelInfo = DimStyle().Render("  " + mdl.ModelID)
					break
				}
			}
		}

		row := marker + name + modelInfo
		if isSelected {
			row = SelectedRow(accent).Render(row)
		}
		sb.WriteString(row + "\n")
	}

	sb.WriteString("\n")
	sb.WriteString(DimStyle().Render("[↑↓] Navigate  [Enter] Switch  [Esc] Close"))

	return OverlayStyle().Render(sb.String())
}

// renderHelp renders the keyboard shortcuts help overlay.
func (m Model) renderHelp(accent string) string {
	var sb strings.Builder
	sb.WriteString(TitleStyle().Render("⌨  Keyboard Shortcuts") + "\n\n")

	rows := [][2]string{
		{"↑↓", "Navigate"},
		{"Tab", "Switch Agent"},
		{"Enter", "Select / Save"},
		{"Esc", "Back (→ Home)"},
		{"q", "Quit"},
		{"?", "Toggle this help"},
		{"", ""},
		{"--- Home ---", ""},
		{"Enter", "Open Provider Management"},
		{"s", "Switch provider"},
		{"", ""},
		{"--- Providers ---", ""},
		{"Enter", "Switch to provider"},
		{"e", "Edit provider"},
		{"n", "New provider"},
		{"d", "Delete provider"},
		{"c", "Clone provider"},
		{"i", "Import config"},
		{"/", "Search"},
		{"", ""},
		{"--- Edit ---", ""},
		{"Tab", "Next field"},
		{"Enter", "Save"},
	}

	for _, row := range rows {
		if row[0] == "" {
			sb.WriteString("\n")
			continue
		}
		if strings.HasPrefix(row[0], "---") {
			sb.WriteString(DimStyle().Render("  "+strings.Trim(row[0], "- ")) + "\n")
			continue
		}
		key := AccentStyle(accent).Render(fmt.Sprintf("  %-12s", row[0]))
		desc := DimStyle().Render(row[1])
		sb.WriteString(key + " " + desc + "\n")
	}

	sb.WriteString("\n" + DimStyle().Render("Press ? or Esc to close"))

	return OverlayStyle().Render(sb.String())
}

// renderToast renders the toast notification
func (m Model) renderToast() string {
	return ToastStyle(m.toastType).Render("  " + m.toastMessage)
}

// renderFooter renders the bottom status bar
func (m Model) renderFooter(accent string) string {
	// Different hints based on current route
	var hints string
	switch m.route {
	case RouteHome:
		// Use selected agent's accent color on Home page
		agentID := m.registry.List()[m.homeAgentIndex]
		agentAccent := GetAgentAccent(agentID)
		hints = "[Tab] Agent  [Enter] Providers  [s] Switch  [q] Quit  [?] Help"
		return FooterStyle(accent).Width(m.width).Render(
			AccentStyle(agentAccent).Render(" " + hints),
		)
	case RouteProviderList:
		hints = "[Tab] Agent  [↑↓] Navigate  [Enter] Switch  [e] Edit  [n] New  [d] Delete  [c] Clone  [i] Import  [Esc] Home"
	case RouteProviderDetail:
		hints = "[Tab] Field  [↑↓] Navigate  [Enter] Save  [Esc] Back"
	}

	return FooterStyle(accent).Width(m.width).Render(
		AccentStyle(accent).Render(" " + hints),
	)
}

// ─── Form helpers ──────────────────────────────────────────────────────────

func (m *Model) initForm() {
	isClaude := m.currentAgent == "claude"

	// Base form fields — only Claude uses both APIKey and APIToken;
	// other agents only need APIKey.
	if isClaude {
		m.formFields = []textinput.Model{
			newTextInput("Provider name"),
			newTextInput("Description"),
			newTextInput("API Key (ANTHROPIC_AUTH_TOKEN)"),
			newTextInput("API Token (ANTHROPIC_API_KEY)"),
			newTextInput("Base URL (ANTHROPIC_BASE_URL)"),
		}
		m.formStaticCount = 5
	} else {
		m.formFields = []textinput.Model{
			newTextInput("Provider name"),
			newTextInput("Description"),
			newTextInput("API Key"),
			newTextInput("Base URL"),
		}
		m.formStaticCount = 4
	}

	// Add one text input per model (for the model name/ID)
	if m.editProvider != nil {
		for _, a := range m.editProvider.Agents {
			if a.AgentID == m.currentAgent {
				for _, mdl := range a.Models {
					// Set placeholder based on agent type
					placeholder := "model name"
					if isClaude {
						// Claude: use descriptive placeholder based on env key
						switch mdl.EnvKey {
						case "ANTHROPIC_MODEL":
							placeholder = "default model name"
						case "ANTHROPIC_DEFAULT_HAIKU_MODEL":
							placeholder = "haiku model name"
						case "ANTHROPIC_DEFAULT_SONNET_MODEL":
							placeholder = "sonnet model name"
						case "ANTHROPIC_DEFAULT_OPUS_MODEL":
							placeholder = "opus model name"
						case "ANTHROPIC_REASONING_MODEL":
							placeholder = "reasoning model name"
						}
					}
					ti := newTextInput(placeholder)
					ti.SetValue(mdl.ModelID)
					m.formFields = append(m.formFields, ti)
				}
				break
			}
		}
	}

	m.formFocusIndex = 0
	m.formInModels = false

	if m.editProvider != nil {
		m.formFields[0].SetValue(m.editProvider.Name)
		m.formFields[1].SetValue(m.editProvider.Description)
		for _, a := range m.editProvider.Agents {
			if a.AgentID == m.currentAgent {
				m.formFields[2].SetValue(a.APIKey)
				if isClaude {
					m.formFields[3].SetValue(a.APIToken)
					m.formFields[4].SetValue(a.BaseURL)
				} else {
					m.formFields[3].SetValue(a.BaseURL)
				}
				break
			}
		}
	}

	// Always focus the first field when entering the form
	if len(m.formFields) > 0 {
		m.formFields[0].Focus()
	}
}

func newTextInput(placeholder string) textinput.Model {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.CharLimit = 256
	ti.Width = 50
	return ti
}

func (m Model) handleFormKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "tab":
		m.formFields[m.formFocusIndex].Blur()
		m.formFocusIndex++
		if m.formFocusIndex >= len(m.formFields) {
			m.formFocusIndex = 0
		}
		m.formFields[m.formFocusIndex].Focus()
		return m, nil
	case "shift+tab":
		m.formFields[m.formFocusIndex].Blur()
		m.formFocusIndex--
		if m.formFocusIndex < 0 {
			m.formFocusIndex = len(m.formFields) - 1
		}
		m.formFields[m.formFocusIndex].Focus()
		return m, nil
	case "up":
		if m.formFocusIndex > 0 {
			m.formFields[m.formFocusIndex].Blur()
			m.formFocusIndex--
			m.formFields[m.formFocusIndex].Focus()
		}
		return m, nil
	case "down":
		if m.formFocusIndex < len(m.formFields)-1 {
			m.formFields[m.formFocusIndex].Blur()
			m.formFocusIndex++
			m.formFields[m.formFocusIndex].Focus()
		}
		return m, nil
	case "enter":
		// Save the provider
		return m.saveProvider()
	case "esc":
		m.route = RouteProviderList
		m.focus = FocusContent
		m.editProvider = nil
		m.formInModels = false
		return m, nil
	default:
		// Pass to active text input
		var cmd tea.Cmd
		m.formFields[m.formFocusIndex], cmd = m.formFields[m.formFocusIndex].Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *Model) saveProvider() (tea.Model, tea.Cmd) {
	m.editProvider.Name = m.formFields[0].Value()
	m.editProvider.Description = m.formFields[1].Value()
	m.editProvider.AgentID = m.currentAgent

	// Update the current agent's config in the provider
	for i, a := range m.editProvider.Agents {
		if a.AgentID == m.currentAgent {
			m.editProvider.Agents[i].APIKey = m.formFields[2].Value()
			if m.currentAgent == "claude" {
				m.editProvider.Agents[i].APIToken = m.formFields[3].Value()
				m.editProvider.Agents[i].BaseURL = m.formFields[4].Value()
			} else {
				m.editProvider.Agents[i].BaseURL = m.formFields[3].Value()
			}

			// Collect model names from the form fields
			for j := range a.Models {
				fIdx := m.formStaticCount + j
				if fIdx < len(m.formFields) {
					m.editProvider.Agents[i].Models[j].ModelID = m.formFields[fIdx].Value()
				}
			}
			break
		}
	}

	var err error
	if m.isNewProvider {
		err = m.store.CreateProvider(m.editProvider)
	} else {
		err = m.store.UpdateProvider(m.editProvider)
	}

	if err != nil {
		toast := func() tea.Msg {
			return toastMsg{message: fmt.Sprintf("Error saving: %v", err), typ: "error"}
		}
		return m, toast
	}

	saved := *m.editProvider
	return m, func() tea.Msg { return providerSavedMsg{provider: saved} }
}

func makeDefaultModels(adapter agent.Adapter) []store.ModelConfig {
	var configs []store.ModelConfig

	if adapter.ID() == "claude" {
		// Claude uses per-model env vars (ANTHROPIC_MODEL, ANTHROPIC_DEFAULT_SONNET_MODEL, …)
		envKeys := agent.EnvModelKeys
		for i, envKey := range envKeys {
			configs = append(configs, store.ModelConfig{
				ModelID:   "",
				EnvKey:    envKey,
				Enabled:   true,
				IsDefault: i == 0,
			})
		}
	} else {
		// Other agents only support a single "model" field
		configs = append(configs, store.ModelConfig{
			ModelID:   "",
			EnvKey:    "model",
			Enabled:   true,
			IsDefault: true,
		})
	}

	return configs
}
