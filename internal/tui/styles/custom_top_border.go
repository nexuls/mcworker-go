package styles

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func CustomTopBorder(width int, borderColorVal lipgloss.Color, title string, content string) string {
	var style lipgloss.Style
	customBorder := lipgloss.Border{
		Top:         "─",
		Bottom:      "─",
		Left:        "│",
		Right:       "│",
		TopLeft:     "╭",
		TopRight:    "╮",
		BottomLeft:  "╰",
		BottomRight: "╯",
	}
	style = lipgloss.NewStyle().
		Border(customBorder, false, true, true, true). // no bottom border
		BorderForeground(borderColorVal).
		BorderBackground(CardBgColor).
		Background(CardBgColor).
		Padding(0, 1).
		Width(width)

	return buildTopBorder(width, borderColorVal, title) + "\n" + style.Render(content)
}

// buildTopBorder creates a top border with title
func buildTopBorder(width int, borderColorVal lipgloss.Color, title string) string {
	// Rounded border characters
	const topLeft = "╭"
	const topRight = "╮"
	const horizontal = "─"

	labelLen := len(title)

	// Calculate border segments
	// Total width = bottomLeft + horizontal chars + bottomRight
	innerWidth := width - 2 // subtract corners
	if innerWidth < labelLen+4 {
		// Not enough space, just build plain border
		borderStyle := lipgloss.NewStyle().Foreground(borderColorVal).Background(CardBgColor)
		return borderStyle.Render(topLeft + strings.Repeat(horizontal, innerWidth) + topRight)
	}

	// Position label near the right side
	leftPadding := 1
	rightBorderLen := innerWidth - labelLen - leftPadding + 2

	borderStyle := lipgloss.NewStyle().Foreground(borderColorVal).Background(CardBgColor)
	labelStyle := lipgloss.NewStyle().Foreground(borderColorVal).Background(CardBgColor)

	leftPart := borderStyle.Render(topLeft + strings.Repeat(horizontal, leftPadding))
	labelPart := labelStyle.Render(title)
	rightPart := borderStyle.Render(strings.Repeat(horizontal, rightBorderLen) + topRight)

	return leftPart + labelPart + rightPart
}
