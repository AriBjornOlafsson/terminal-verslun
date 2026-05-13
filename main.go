package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
	"github.com/charmbracelet/ssh"
)

const (
	host    = "0.0.0.0"
	port    = 2222
	keyPath = ".ssh/id_ed25519"
)

func main() {
	_ = os.MkdirAll(".ssh", 0700)

	s, err := wish.NewServer(
		wish.WithAddress(fmt.Sprintf("%s:%d", host, port)),
		wish.WithHostKeyPath(keyPath),
		wish.WithMiddleware(
			bubbletea.Middleware(teaHandler),
			logging.Middleware(),
		),
	)
	if err != nil {
		log.Fatalf("could not create server: %v", err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	log.Printf("Terminal Verslun running on ssh://%s:%d", host, port)
	log.Printf("Connect with: ssh localhost -p %d", port)

	go func() {
		if err := s.ListenAndServe(); err != nil {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-done
	log.Println("Shutting down...")
	if err := s.Shutdown(context.Background()); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}

func teaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	pty, _, _ := s.Pty()
	w := pty.Window.Width
	h := pty.Window.Height
	if w == 0 {
		w = 120
	}
	if h == 0 {
		h = 40
	}
	m := newModel(w, h)
	return m, []tea.ProgramOption{tea.WithAltScreen()}
}
