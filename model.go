package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tab int

const (
	tabShop tab = iota
	tabCart
	tabAbout
)

type model struct {
	tab        tab
	selected   int
	cart       []CartItem
	width      int
	height     int
	checked_out bool
}

func newModel(w, h int) model {
	return model{
		tab:    tabShop,
		width:  w,
		height: h,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		// Reset checkout state on any navigation
		if msg.String() != "enter" {
			m.checked_out = false
		}

		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		// Tab navigation
		case "s":
			m.tab = tabShop
		case "a":
			m.tab = tabAbout
		case "c":
			m.tab = tabCart

		// Shop navigation
		case "up", "k":
			if m.tab == tabShop && m.selected > 0 {
				m.selected--
			}
		case "down", "j":
			if m.tab == tabShop && m.selected < len(catalog)-1 {
				m.selected++
			}

		// Add to cart
		case "enter", "+":
			if m.tab == tabShop {
				m.addToCart(catalog[m.selected])
			} else if m.tab == tabCart && !m.checked_out {
				if len(m.cart) > 0 {
					m.checked_out = true
				}
			}

		// Remove from cart
		case "-":
			if m.tab == tabShop {
				m.removeFromCart(catalog[m.selected])
			}

		// Clear cart
		case "x":
			if m.tab == tabCart {
				m.cart = nil
				m.checked_out = false
			}
		}
	}

	return m, nil
}

func (m model) View() string {
	var body string
	switch m.tab {
	case tabShop:
		body = renderShop(m)
	case tabCart:
		body = renderCart(m)
	case tabAbout:
		body = renderAbout(m)
	}

	header := renderHeader(m)
	footer := renderFooter(m)

	// Calculate body height to fill terminal
	headerLines := strings.Count(header, "\n") + 1
	footerLines := strings.Count(footer, "\n") + 1
	bodyHeight := m.height - headerLines - footerLines - 1
	if bodyHeight < 1 {
		bodyHeight = 1
	}

	bodyBlock := lipgloss.NewStyle().
		Width(m.width).
		Height(bodyHeight).
		Render(body)

	return fmt.Sprintf("%s\n%s\n%s", header, bodyBlock, footer)
}

func (m *model) addToCart(p Product) {
	for i, item := range m.cart {
		if item.Product.Name == p.Name {
			m.cart[i].Quantity++
			return
		}
	}
	m.cart = append(m.cart, CartItem{Product: p, Quantity: 1})
}

func (m *model) removeFromCart(p Product) {
	for i, item := range m.cart {
		if item.Product.Name == p.Name {
			if item.Quantity > 1 {
				m.cart[i].Quantity--
			} else {
				m.cart = append(m.cart[:i], m.cart[i+1:]...)
			}
			return
		}
	}
}

func (m model) cartQty(p Product) int {
	for _, item := range m.cart {
		if item.Product.Name == p.Name {
			return item.Quantity
		}
	}
	return 0
}

func (m model) cartTotal() int {
	total := 0
	for _, item := range m.cart {
		total += item.Product.Price * item.Quantity
	}
	return total
}

func (m model) cartCount() int {
	count := 0
	for _, item := range m.cart {
		count += item.Quantity
	}
	return count
}
