package tui

// Tokyo Night color scheme + Agent brand colors as defined in the UI design doc.

// GlobalColors holds the Tokyo Night palette.
var GlobalColors = struct {
	Background   string
	Surface      string
	SurfaceHover string
	Overlay      string
	Text         string
	TextDim      string
	TextMuted    string
	Success      string
	Warning      string
	Error        string
	Info         string
	Border       string
	BorderActive string
}{
	Background:   "#1a1b26",
	Surface:      "#24283b",
	SurfaceHover: "#2f3348",
	Overlay:      "#414868",
	Text:         "#c0caf5",
	TextDim:      "#565f89",
	TextMuted:    "#3b4261",
	Success:      "#9ece6a",
	Warning:      "#e0af68",
	Error:        "#f7768e",
	Info:         "#7aa2f7",
	Border:       "#3b4261",
	BorderActive: "#7aa2f7",
}

// AgentColors holds brand colors for each agent.
type AgentColors struct {
	Primary   string
	Secondary string
	Icon      string
}

// AgentBrandColors maps agent IDs to their brand colors.
var AgentBrandColors = map[string]AgentColors{
	"claude":   {Primary: "#d4a574", Secondary: "#e8c9a0", Icon: "◈"},
	"codex":    {Primary: "#00d4aa", Secondary: "#00f5c4", Icon: "⊕"},
	"gemini":   {Primary: "#4285f4", Secondary: "#669df6", Icon: "✦"},
	"opencode": {Primary: "#ff6b35", Secondary: "#ff8c5a", Icon: "⟨⟩"},
	"hermes":   {Primary: "#c084fc", Secondary: "#d8b4fe", Icon: "◎"},
	"openclaw": {Primary: "#f472b6", Secondary: "#f9a8d4", Icon: "🦀"},
}

// GetAgentAccent returns the primary color for an agent, defaulting to Info.
func GetAgentAccent(agentID string) string {
	if colors, ok := AgentBrandColors[agentID]; ok {
		return colors.Primary
	}
	return GlobalColors.Info
}

// GetAgentIcon returns the icon for an agent.
func GetAgentIcon(agentID string) string {
	if colors, ok := AgentBrandColors[agentID]; ok {
		return colors.Icon
	}
	return "⚡"
}
