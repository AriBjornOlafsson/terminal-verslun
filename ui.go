package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	// Colors — Icelandic flag palette + terminal green
	colorBlue   = lipgloss.Color("#003897")
	colorRed    = lipgloss.Color("#d72828")
	colorWhite  = lipgloss.Color("#f5f5f5")
	colorGray   = lipgloss.Color("#555555")
	colorDim    = lipgloss.Color("#333333")
	colorGreen  = lipgloss.Color("#00ff99")
	colorYellow = lipgloss.Color("#ffcc00")
	colorBg     = lipgloss.Color("#0d0d0d")

	styleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorWhite).
			Background(colorBlue).
			PaddingLeft(2).
			PaddingRight(2)

	styleTab = lipgloss.NewStyle().
			Foreground(colorGray).
			PaddingLeft(1).
			PaddingRight(1)

	styleTabActive = lipgloss.NewStyle().
			Foreground(colorWhite).
			Background(colorDim).
			Bold(true).
			PaddingLeft(1).
			PaddingRight(1)

	styleTabBorder = lipgloss.NewStyle().
			Foreground(colorGray)

	styleProductSelected = lipgloss.NewStyle().
				Foreground(colorGreen).
				Bold(true)

	styleProductNormal = lipgloss.NewStyle().
				Foreground(colorWhite)

	styleProductDesc = lipgloss.NewStyle().
				Foreground(colorGray)

	stylePrice = lipgloss.NewStyle().
			Foreground(colorYellow).
			Bold(true)

	stylePriceLarge = lipgloss.NewStyle().
			Foreground(colorYellow).
			Bold(true).
			PaddingLeft(1)

	styleSection = lipgloss.NewStyle().
			Foreground(colorBlue).
			Bold(true)

	styleHelp = lipgloss.NewStyle().
			Foreground(colorGray)

	styleDivider = lipgloss.NewStyle().
			Foreground(colorDim)

	styleCartEmpty = lipgloss.NewStyle().
			Foreground(colorGray).
			Italic(true)

	styleTotal = lipgloss.NewStyle().
			Foreground(colorWhite).
			Bold(true)

	styleSuccess = lipgloss.NewStyle().
			Foreground(colorGreen).
			Bold(true)

	styleError = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)
)

func renderHeader(m model) string {
	tab := func(label string, active bool) string {
		if active {
			return styleTabActive.Render(label)
		}
		return styleTab.Render(label)
	}

	cartLabel := fmt.Sprintf("c  karfan  kr %s  [%d]",
		formatPrice(m.cartTotal()),
		m.cartCount(),
	)

	tabs := lipgloss.JoinHorizontal(lipgloss.Top,
		styleTabBorder.Render("┌"),
		border(tab("   terminal verslun   ", m.tab == tabShop), false),
		styleTabBorder.Render("┬"),
		border(tab("   s  shop   ", m.tab == tabShop), false),
		styleTabBorder.Render("┬"),
		border(tab("   a  about  ", m.tab == tabAbout), false),
		styleTabBorder.Render("┬"),
		border(tab("   "+cartLabel, m.tab == tabCart), false),
		styleTabBorder.Render("┐"),
	)

	bottom := styleTabBorder.Render(
		"└" + strings.Repeat("─", max(0, m.width-2)) + "┘",
	)

	return tabs + "\n" + bottom
}

func border(s string, bottom bool) string {
	return s
}

func renderShop(m model) string {
	if len(catalog) == 0 {
		return styleCartEmpty.Render("\n  no products available.\n")
	}

	leftWidth := 26
	rightWidth := m.width - leftWidth - 6
	if rightWidth < 20 {
		rightWidth = 20
	}

	// Left: product list
	var left strings.Builder
	left.WriteString("\n")
	left.WriteString(styleSection.Render(" ~ vörur ~") + "\n")
	for i, p := range catalog {
		line := fmt.Sprintf(" %s  %s", p.Emoji, p.Name)
		if i == m.selected {
			left.WriteString(styleProductSelected.Render(line) + "\n")
		} else {
			left.WriteString(styleProductNormal.Render(line) + "\n")
		}
	}

	// Right: product detail
	p := catalog[m.selected]
	var right strings.Builder
	right.WriteString("\n")
	right.WriteString(styleProductSelected.Render(p.Emoji+"  "+p.Name) + "\n")
	right.WriteString("\n")
	right.WriteString(stylePrice.Render(fmt.Sprintf("kr %s", formatPrice(p.Price))) + "\n")
	right.WriteString("\n")

	lines := strings.Split(p.Description, "\n")
	for _, l := range lines {
		right.WriteString(styleProductDesc.Render("  "+l) + "\n")
	}

	right.WriteString("\n")

	// Qty in cart
	qty := m.cartQty(p)
	if qty > 0 {
		right.WriteString(styleSuccess.Render(fmt.Sprintf("  ✓ %d í körfunni", qty)) + "\n")
	} else {
		right.WriteString(styleHelp.Render("  enter / + til að setja í körfu") + "\n")
	}

	leftBlock := lipgloss.NewStyle().Width(leftWidth).Render(left.String())
	rightBlock := lipgloss.NewStyle().Width(rightWidth).Render(right.String())

	return lipgloss.JoinHorizontal(lipgloss.Top, leftBlock, "  ", rightBlock)
}

func renderCart(m model) string {
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(styleSection.Render("  karfan þín  ") + "\n\n")

	if len(m.cart) == 0 {
		b.WriteString(styleCartEmpty.Render("  karfan er tóm.\n\n  farðu í búðina og settu eitthvað í hana.") + "\n")
		return b.String()
	}

	for _, item := range m.cart {
		line := fmt.Sprintf("  %s  %-20s  x%d  %s",
			item.Product.Emoji,
			item.Product.Name,
			item.Quantity,
			stylePriceLarge.Render(fmt.Sprintf("kr %s", formatPrice(item.Product.Price*item.Quantity))),
		)
		b.WriteString(styleProductNormal.Render(line) + "\n")
	}

	b.WriteString("\n")
	b.WriteString(styleDivider.Render("  "+strings.Repeat("─", 48)) + "\n")
	b.WriteString(styleTotal.Render(fmt.Sprintf("  Samtals:  kr %s", formatPrice(m.cartTotal()))) + "\n")
	b.WriteString("\n")

	if m.checked_out {
		b.WriteString(styleSuccess.Render("  ✓ Pöntun móttekin! Takk fyrir viðskiptin.") + "\n")
		b.WriteString(styleHelp.Render("  (þetta er gerviverslun — engin pylsa er á leiðinni)") + "\n")
	} else {
		b.WriteString(styleHelp.Render("  enter greiða   x tæma körfuna") + "\n") // körfuna = acc. def. ✓
	}

	return b.String()
}

func renderAbout(m model) string {
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(styleSection.Render("  um Terminal Verslun  ") + "\n\n")
	b.WriteString(styleProductNormal.Render("  Velkomin í Terminal Verslun 🇮🇸") + "\n\n")
	b.WriteString(styleProductDesc.Render("  Íslenska netverslunin sem keyrir í terminal.") + "\n")
	b.WriteString(styleProductDesc.Render("  Engir vafraflipar. Engar auglýsingar.") + "\n")
	b.WriteString(styleProductDesc.Render("  Bara SSH og góðar vörur.") + "\n\n")
	b.WriteString(styleProductDesc.Render("  Tengdu þig:") + "\n")
	b.WriteString(stylePrice.Render("    ssh localhost -p 2222") + "\n\n")
	b.WriteString(styleProductDesc.Render("  Byggt með:") + "\n")
	b.WriteString(styleHelp.Render("    Go · Charm · BubbleTea · Lipgloss · Wish") + "\n\n")
	b.WriteString(styleProductDesc.Render("  Innblásið af terminal.shop 🤍") + "\n")
	return b.String()
}

func renderHelp(m model) string {
	var parts []string
	switch m.tab {
	case tabShop:
		parts = []string{"↑/↓ vörur", "+ setja í körfu", "- taka úr körfu", "c karfan", "a um", "q hætta"}
	case tabCart:
		parts = []string{"enter greiða", "x tæma körfuna", "s búðin", "q hætta"}
	case tabAbout:
		parts = []string{"s búðin", "c karfan", "q hætta"}
	}
	return styleHelp.Render("  " + strings.Join(parts, "   "))
}

func renderFooter(m model) string {
	div := styleDivider.Render(strings.Repeat("─", m.width))
	help := renderHelp(m)
	return div + "\n" + help
}

func formatPrice(isk int) string {
	s := fmt.Sprintf("%d", isk)
	// Insert thousands separator
	if len(s) > 3 {
		return s[:len(s)-3] + "." + s[len(s)-3:]
	}
	return s
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
