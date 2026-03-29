package main

import (
	"log"

	"github.com/rezadeveloper97/telegrambot-core/internal/application/command"
	"github.com/rezadeveloper97/telegrambot-core/internal/domain/fsm"
	"github.com/rezadeveloper97/telegrambot-core/internal/infrastructure/config"
	"github.com/rezadeveloper97/telegrambot-core/internal/infrastructure/i18n"
	"github.com/rezadeveloper97/telegrambot-core/internal/infrastructure/storage/sqlite"
	tg "github.com/rezadeveloper97/telegrambot-core/internal/infrastructure/telegram"
	server "github.com/rezadeveloper97/telegrambot-core/internal/interface/http"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	translator, err := i18n.NewTranslator("locales", "en")
	if err != nil {
		log.Fatalf("i18n: %v", err)
	}

	db, err := sqlite.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("db: %v", err)
	}

	sessionRepo := sqlite.NewSessionRepository(db)
	_ = sqlite.NewUserRepository(db)

	client := tg.NewClient(cfg.TelegramToken)
	sender := tg.NewSender(client)

	// ============================================
	// DEFINE YOUR BOT'S CONVERSATION FLOW HERE
	// ============================================
	machine := fsm.NewMachine([]fsm.Transition{
		{From: fsm.StateIdle, Event: "start", To: fsm.StateAwaitingLang},
		{From: fsm.StateAwaitingLang, Event: "lang_chosen", To: fsm.StateMainMenu},
		// add more transitions...
	})

	handleMsg := command.NewHandleMessage(sessionRepo, sender, translator, machine)
	webhook := tg.NewWebhookHandler(handleMsg)

	srv := server.NewServer(cfg.Port, webhook)
	log.Fatal(srv.Start())
}
