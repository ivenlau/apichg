package tui

import "github.com/charmbracelet/lipgloss"

// Style functions that take accent color as parameter for dynamic theming.

func BaseStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(GlobalColors.Text))
}

func DimStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(GlobalColors.TextDim))
}

func MutedStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(GlobalColors.TextMuted))
}

func AccentStyle(accent string) lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(accent)).
		Bold(true)
}

func SuccessStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(GlobalColors.Success))
}

func ErrorStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(GlobalColors.Error))
}

func WarningStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(GlobalColors.Warning))
}

// Card renders a bordered card with optional accent border.
func CardStyle(accent string, active bool) lipgloss.Style {
	borderColor := lipgloss.Color(GlobalColors.Border)
	if active {
		borderColor = lipgloss.Color(accent)
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(1, 2).
		MarginTop(1)
}

// Button renders a button-like element with accent background.
func ButtonStyle(accent string) lipgloss.Style {
	return lipgloss.NewStyle().
		Background(lipgloss.Color(accent)).
		Foreground(lipgloss.Color(GlobalColors.Background)).
		Padding(0, 2).
		Bold(true)
}

// DimButton renders a secondary button.
func DimButtonStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(GlobalColors.TextDim)).
		Padding(0, 2)
}

// NavItemStyle returns style for navigation items.
func NavItemStyle(accent string, active bool) lipgloss.Style {
	s := lipgloss.NewStyle().Padding(0, 1)
	if active {
		s = s.Foreground(lipgloss.Color(accent)).Bold(true)
	} else {
		s = s.Foreground(lipgloss.Color(GlobalColors.TextDim))
	}
	return s
}

// Badge renders a status badge.
func BadgeStyle(status string) lipgloss.Style {
	var color string
	switch status {
	case "active", "success", "configured":
		color = GlobalColors.Success
	case "warning":
		color = GlobalColors.Warning
	case "error", "disabled":
		color = GlobalColors.Error
	default:
		color = GlobalColors.TextDim
	}
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(color)).
		Bold(true)
}

// HeaderStyle for the top bar.
func HeaderStyle(accent string) lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(GlobalColors.Text)).
		Padding(0, 0).
		BorderBottom(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color(accent))
}

// FooterStyle for the bottom bar.
func FooterStyle(accent string) lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(GlobalColors.TextDim)).
		Padding(0, 0).
		BorderTop(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color(accent))
}

// NavPaneStyle for the left sidebar.
func NavPaneStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Background(lipgloss.Color(GlobalColors.Surface)).
		Padding(1, 2).
		BorderRight(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color(GlobalColors.Border))
}

// OverlayStyle for modals.
func OverlayStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(GlobalColors.Info)).
		Padding(2, 4)
}

// ToastStyle for notification toasts.
func ToastStyle(status string) lipgloss.Style {
	var color string
	switch status {
	case "success":
		color = GlobalColors.Success
	case "error":
		color = GlobalColors.Error
	case "warning":
		color = GlobalColors.Warning
	default:
		color = GlobalColors.Info
	}
	return lipgloss.NewStyle().
		Background(lipgloss.Color(GlobalColors.Surface)).
		BorderLeft(true).
		BorderStyle(lipgloss.ThickBorder()).
		BorderForeground(lipgloss.Color(color)).
		Foreground(lipgloss.Color(GlobalColors.Text)).
		Padding(0, 2)
}

// TitleStyle for page/section titles.
func TitleStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(GlobalColors.Text)).
		Bold(true).
		Padding(0, 1)
}

// SelectedRow renders a highlighted table row.
func SelectedRow(accent string) lipgloss.Style {
	return lipgloss.NewStyle().
		Background(lipgloss.Color(GlobalColors.SurfaceHover)).
		BorderLeft(true).
		BorderStyle(lipgloss.ThickBorder()).
		BorderForeground(lipgloss.Color(accent)).
		Padding(0, 1)
}

// Centered X/Y position helper
func Center(width, height int) lipgloss.Position {
	return lipgloss.Position(lipgloss.Center)
}
