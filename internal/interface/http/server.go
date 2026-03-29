package http

import (
	"log"
	"net/http"

	"github.com/rezadeveloper97/telegrambot-core/internal/infrastructure/telegram"
)

type Server struct {
	mux  *http.ServeMux
	port string
}

func NewServer(port string, webhook *telegram.WebhookHandler) *Server {
	mux := http.NewServeMux()
	mux.Handle("/webhook", webhook)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	return &Server{mux: mux, port: port}
}

func (s *Server) Start() error {
	log.Printf("Listening on :%s", s.port)
	return http.ListenAndServe(":"+s.port, s.mux)
}
