# CLAUDE.md — Go Telegram Bot Template

> Clone this repo → rename module → build your bot.
> Zero external packages except one CGO-free SQLite driver.

-----

## Quick Start (after clone)

```bash
# 1. Rename module
find . -type f -name "*.go" | xargs sed -i 's|github.com/you/bot-template|github.com/you/MY-BOT|g'
sed -i 's|github.com/you/bot-template|github.com/you/MY-BOT|g' go.mod

# 2. Copy env
cp .env.example .env

# 3. Run
go run main.go
```

-----

## Project Structure

```
.
├── CLAUDE.md
├── .env.example
├── go.mod
├── main.go                             # Wire everything here — pure DI, no logic
│
├── internal/
│   │
│   ├── domain/                         # 🔴 Pure business logic. ZERO external deps.
│   │   ├── entity/
│   │   │   ├── user.go                 # User entity (immutable)
│   │   │   └── session.go              # Conversation session entity
│   │   ├── valueobject/
│   │   │   ├── chat_id.go
│   │   │   ├── user_id.go
│   │   │   ├── language.go             # Language value object (fa, en, ar ...)
│   │   │   └── state.go                # FSM State value object
│   │   ├── repository/
│   │   │   ├── user_repository.go      # Interface
│   │   │   └── session_repository.go   # Interface
│   │   └── fsm/
│   │       ├── machine.go              # FSM engine (transitions, guards)
│   │       └── states.go               # All bot states defined here
│   │
│   ├── application/                    # 🟡 Use cases. Depends only on domain interfaces.
│   │   ├── command/
│   │   │   ├── start_command.go        # /start → register user, set lang, welcome
│   │   │   ├── change_lang_command.go  # User picks language
│   │   │   └── handle_message.go       # Generic text → FSM dispatch
│   │   ├── query/
│   │   │   └── get_user_query.go
│   │   └── port/
│   │       ├── telegram_port.go        # SendMessage, SendKeyboard, AnswerCallback
│   │       ├── session_port.go         # GetSession, SaveSession
│   │       └── i18n_port.go            # Translate(key, lang, args) string
│   │
│   ├── infrastructure/                 # 🟢 Implements ports. Talks to the world.
│   │   ├── telegram/
│   │   │   ├── client.go               # Raw HTTP → Telegram API
│   │   │   ├── sender.go               # Implements telegram_port.go
│   │   │   ├── webhook_handler.go      # POST /webhook → dispatch to use cases
│   │   │   └── types.go                # Update, Message, CallbackQuery structs
│   │   ├── storage/
│   │   │   ├── sqlite/
│   │   │   │   ├── db.go               # Open DB, run migrations
│   │   │   │   ├── user_repo.go        # Implements user_repository.go
│   │   │   │   └── session_repo.go     # Implements session_repository.go
│   │   │   └── memory/
│   │   │       ├── user_repo.go        # For tests / no-persistence mode
│   │   │       └── session_repo.go
│   │   ├── i18n/
│   │   │   ├── loader.go               # Loads JSON files from locales/
│   │   │   └── translator.go           # Implements i18n_port.go
│   │   └── config/
│   │       └── config.go               # Reads .env / os.Getenv
│   │
│   └── interface/
│       └── http/
│           └── server.go               # ListenAndServe, routes /webhook /health
│
├── locales/                            # 🌐 i18n JSON files
│   ├── en.json
│   ├── fa.json
│   └── ar.json
│
└── pkg/
    └── logger/
        └── logger.go                   # Structured logger (no external lib)
```

-----

## Layer Rules (NEVER break these)

```
Domain ← Application ← Infrastructure
Domain ← Application ← Interface

✅ Infrastructure imports Application ports
✅ Application imports Domain
❌ Domain NEVER imports anything internal
❌ Application NEVER imports Infrastructure
❌ Application NEVER imports telegram types
```

-----

## FSM — Conversation State Tracking

Every user has a **State** stored in SQLite. The FSM engine decides what to do next.

### Define States (`internal/domain/fsm/states.go`)

```go
package fsm

type State string

const (
    StateIdle           State = "idle"
    StateAwaitingLang   State = "awaiting_lang"
    StateMainMenu       State = "main_menu"
    // Add your bot-specific states below:
    // StateAwaitingPhone  State = "awaiting_phone"
    // StateConfirmOrder   State = "confirm_order"
)
```

### FSM Machine (`internal/domain/fsm/machine.go`)

```go
package fsm

import "errors"

type TransitionContext struct {
    UserID  int64
    Payload string
}

type Transition struct {
    From   State
    Event  string
    To     State
    Guard  func(ctx TransitionContext) bool // nil = always allowed
    Action func(ctx TransitionContext)      // optional side-effect inside domain
}

type Machine struct {
    transitions []Transition
}

func NewMachine(transitions []Transition) *Machine {
    return &Machine{transitions: transitions}
}

func (m *Machine) Transition(current State, event string, ctx TransitionContext) (State, error) {
    for _, t := range m.transitions {
        if t.From == current && t.Event == event {
            if t.Guard != nil && !t.Guard(ctx) {
                continue
            }
            if t.Action != nil {
                t.Action(ctx)
            }
            return t.To, nil
        }
    }
    return current, errors.New("no valid transition")
}
```

### Register Transitions in `main.go`

```go
machine := fsm.NewMachine([]fsm.Transition{
    {From: fsm.StateIdle,         Event: "start",       To: fsm.StateAwaitingLang},
    {From: fsm.StateAwaitingLang, Event: "lang_chosen", To: fsm.StateMainMenu},
    // 👇 Add your bot's transitions below
})
```

-----

## Session Entity (`internal/domain/entity/session.go`)

```go
package entity

import (
    "time"
    "github.com/you/bot-template/internal/domain/fsm"
    "github.com/you/bot-template/internal/domain/valueobject"
)

type Session struct {
    userID    valueobject.UserID
    state     fsm.State
    lang      valueobject.Language
    data      map[string]string // temp storage across steps
    updatedAt time.Time
}

func NewSession(userID valueobject.UserID, lang valueobject.Language) *Session {
    return &Session{
        userID: userID,
        state:  fsm.StateIdle,
        lang:   lang,
        data:   make(map[string]string),
    }
}

func (s *Session) State() fsm.State           { return s.state }
func (s *Session) Lang() valueobject.Language { return s.lang }
func (s *Session) UserID() valueobject.UserID { return s.userID }

func (s *Session) SetState(state fsm.State)           { s.state = state; s.updatedAt = time.Now() }
func (s *Session) SetLang(lang valueobject.Language)  { s.lang = lang }

// Collect multi-step data (e.g. name → phone → address)
func (s *Session) Set(key, value string)           { s.data[key] = value }
func (s *Session) Get(key string) (string, bool)   { v, ok := s.data[key]; return v, ok }
func (s *Session) ExportData() map[string]string   { return s.data }
func (s *Session) Clear()                          { s.data = make(map[string]string) }
```

-----

## i18n System

### Locale Files (`locales/en.json`)

```json
{
  "welcome": "👋 Welcome, {name}!",
  "choose_language": "🌐 Please choose your language:",
  "main_menu": "📋 Main Menu",
  "btn_help": "❓ Help",
  "btn_settings": "⚙️ Settings",
  "unknown_command": "I didn't understand that. Type /help"
}
```

```json
// locales/fa.json
{
  "welcome": "👋 خوش آمدی، {name}!",
  "choose_language": "🌐 لطفاً زبان خود را انتخاب کنید:",
  "main_menu": "📋 منوی اصلی",
  "btn_help": "❓ راهنما",
  "btn_settings": "⚙️ تنظیمات",
  "unknown_command": "متوجه نشدم. /help تایپ کن"
}
```

### i18n Port (`internal/application/port/i18n_port.go`)

```go
package port

type Translator interface {
    T(key string, lang string, args ...map[string]string) string
}
```

### Translator Implementation (`internal/infrastructure/i18n/translator.go`)

```go
package i18n

import (
    "encoding/json"
    "fmt"
    "os"
    "strings"
)

type Translator struct {
    messages map[string]map[string]string
    fallback string
}

func NewTranslator(localesDir string, fallback string) (*Translator, error) {
    t := &Translator{messages: make(map[string]map[string]string), fallback: fallback}

    entries, err := os.ReadDir(localesDir)
    if err != nil {
        return nil, fmt.Errorf("read locales dir: %w", err)
    }

    for _, e := range entries {
        if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
            continue
        }
        lang := strings.TrimSuffix(e.Name(), ".json")
        data, err := os.ReadFile(localesDir + "/" + e.Name())
        if err != nil {
            return nil, err
        }
        var msgs map[string]string
        if err := json.Unmarshal(data, &msgs); err != nil {
            return nil, fmt.Errorf("parse %s: %w", e.Name(), err)
        }
        t.messages[lang] = msgs
    }
    return t, nil
}

func (t *Translator) T(key string, lang string, args ...map[string]string) string {
    msg, ok := t.messages[lang][key]
    if !ok {
        msg, ok = t.messages[t.fallback][key]
        if !ok {
            return key // return key itself as last resort
        }
    }
    if len(args) > 0 {
        for k, v := range args[0] {
            msg = strings.ReplaceAll(msg, "{"+k+"}", v)
        }
    }
    return msg
}
```

-----

## Language Value Object (`internal/domain/valueobject/language.go`)

```go
package valueobject

import "errors"

type Language struct{ code string }

var supported = map[string]bool{"en": true, "fa": true, "ar": true}

func NewLanguage(code string) (Language, error) {
    if !supported[code] {
        return Language{}, errors.New("unsupported language: " + code)
    }
    return Language{code: code}, nil
}

func DefaultLanguage() Language      { return Language{code: "en"} }
func (l Language) Code() string      { return l.code }
func (l Language) String() string    { return l.code }
```

-----

## SQLite Storage

### DB Setup (`internal/infrastructure/storage/sqlite/db.go`)

```go
package sqlite

import (
    "database/sql"
    _ "modernc.org/sqlite"
    "fmt"
)

func Open(path string) (*sql.DB, error) {
    db, err := sql.Open("sqlite", path)
    if err != nil {
        return nil, fmt.Errorf("open sqlite: %w", err)
    }
    return db, migrate(db)
}

func migrate(db *sql.DB) error {
    _, err := db.Exec(`
        CREATE TABLE IF NOT EXISTS users (
            id         INTEGER PRIMARY KEY,
            chat_id    INTEGER NOT NULL UNIQUE,
            username   TEXT,
            lang       TEXT NOT NULL DEFAULT 'en',
            created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
        );
        CREATE TABLE IF NOT EXISTS sessions (
            user_id    INTEGER PRIMARY KEY,
            state      TEXT NOT NULL DEFAULT 'idle',
            lang       TEXT NOT NULL DEFAULT 'en',
            data       TEXT NOT NULL DEFAULT '{}',
            updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
        );
    `)
    return err
}
```

### Session Repo (`internal/infrastructure/storage/sqlite/session_repo.go`)

```go
package sqlite

import (
    "context"
    "database/sql"
    "encoding/json"
    "fmt"
    "time"

    "github.com/you/bot-template/internal/domain/entity"
    "github.com/you/bot-template/internal/domain/fsm"
    "github.com/you/bot-template/internal/domain/valueobject"
)

type SessionRepository struct{ db *sql.DB }

func NewSessionRepository(db *sql.DB) *SessionRepository {
    return &SessionRepository{db: db}
}

func (r *SessionRepository) FindOrCreate(ctx context.Context, userID valueobject.UserID) (*entity.Session, error) {
    row := r.db.QueryRowContext(ctx,
        `SELECT state, lang, data FROM sessions WHERE user_id = ?`, userID.Value())

    var state, lang, dataJSON string
    err := row.Scan(&state, &lang, &dataJSON)
    if err == sql.ErrNoRows {
        session := entity.NewSession(userID, valueobject.DefaultLanguage())
        return session, r.Save(ctx, session)
    }
    if err != nil {
        return nil, fmt.Errorf("find session: %w", err)
    }

    langVO, _ := valueobject.NewLanguage(lang)
    session := entity.NewSession(userID, langVO)
    session.SetState(fsm.State(state))

    var data map[string]string
    if err := json.Unmarshal([]byte(dataJSON), &data); err == nil {
        for k, v := range data {
            session.Set(k, v)
        }
    }
    return session, nil
}

func (r *SessionRepository) Save(ctx context.Context, s *entity.Session) error {
    data, _ := json.Marshal(s.ExportData())
    _, err := r.db.ExecContext(ctx, `
        INSERT INTO sessions (user_id, state, lang, data, updated_at)
        VALUES (?, ?, ?, ?, ?)
        ON CONFLICT(user_id) DO UPDATE SET
            state = excluded.state,
            lang  = excluded.lang,
            data  = excluded.data,
            updated_at = excluded.updated_at
    `, s.UserID().Value(), string(s.State()), s.Lang().Code(), string(data), time.Now())
    return err
}
```

-----

## Handle Message Use Case (`internal/application/command/handle_message.go`)

```go
package command

import (
    "context"
    "strings"

    "github.com/you/bot-template/internal/application/port"
    "github.com/you/bot-template/internal/domain/fsm"
    "github.com/you/bot-template/internal/domain/repository"
    "github.com/you/bot-template/internal/domain/valueobject"
)

type HandleMessage struct {
    sessions repository.SessionRepository
    sender   port.TelegramSender
    t        port.Translator
    machine  *fsm.Machine
}

func NewHandleMessage(
    sessions repository.SessionRepository,
    sender port.TelegramSender,
    t port.Translator,
    machine *fsm.Machine,
) *HandleMessage {
    return &HandleMessage{sessions, sender, t, machine}
}

type MessageInput struct {
    UserID   int64
    ChatID   int64
    Username string
    Text     string
}

func (h *HandleMessage) Execute(ctx context.Context, input MessageInput) error {
    userID, _ := valueobject.NewUserID(input.UserID)
    session, err := h.sessions.FindOrCreate(ctx, userID)
    if err != nil {
        return err
    }

    lang := session.Lang().Code()
    event := resolveEvent(input.Text, session.State())

    newState, err := h.machine.Transition(session.State(), event, fsm.TransitionContext{
        UserID:  input.UserID,
        Payload: input.Text,
    })

    if err != nil {
        return h.sender.SendMessage(ctx, input.ChatID, h.t.T("unknown_command", lang))
    }

    session.SetState(newState)
    if err := h.sessions.Save(ctx, session); err != nil {
        return err
    }

    return h.respond(ctx, input.ChatID, session)
}

func (h *HandleMessage) respond(ctx context.Context, chatID int64, session *entity.Session) error {
    lang := session.Lang().Code()
    switch session.State() {
    case fsm.StateAwaitingLang:
        return h.sender.SendKeyboard(ctx, chatID,
            h.t.T("choose_language", lang),
            [][]string{{"🇬🇧 English", "🇮🇷 فارسی", "🇸🇦 العربية"}},
        )
    case fsm.StateMainMenu:
        return h.sender.SendKeyboard(ctx, chatID,
            h.t.T("main_menu", lang),
            [][]string{{h.t.T("btn_help", lang), h.t.T("btn_settings", lang)}},
        )
    // 👇 Add cases for your new states here
    }
    return nil
}

// resolveEvent maps raw user text → FSM event string
func resolveEvent(text string, current fsm.State) string {
    text = strings.TrimSpace(strings.ToLower(text))
    switch {
    case text == "/start":
        return "start"
    case text == "🇬🇧 english" || text == "en":
        return "lang_chosen"
    case text == "🇮🇷 فارسی" || text == "fa":
        return "lang_chosen"
    case text == "🇸🇦 العربية" || text == "ar":
        return "lang_chosen"
    // 👇 Add your event mappings here
    default:
        return text
    }
}
```

-----

## Telegram Port (`internal/application/port/telegram_port.go`)

```go
package port

import "context"

type TelegramSender interface {
    SendMessage(ctx context.Context, chatID int64, text string) error
    SendKeyboard(ctx context.Context, chatID int64, text string, rows [][]string) error
    SendInlineKeyboard(ctx context.Context, chatID int64, text string, rows [][]InlineButton) error
    AnswerCallback(ctx context.Context, callbackID string) error
    DeleteMessage(ctx context.Context, chatID int64, messageID int) error
}

type InlineButton struct {
    Text string
    Data string
    URL  string
}
```

-----

## Webhook Handler (`internal/infrastructure/telegram/webhook_handler.go`)

```go
package telegram

import (
    "encoding/json"
    "log"
    "net/http"
    "strings"

    "github.com/you/bot-template/internal/application/command"
)

type WebhookHandler struct {
    handleMsg *command.HandleMessage
}

func NewWebhookHandler(handleMsg *command.HandleMessage) *WebhookHandler {
    return &WebhookHandler{handleMsg: handleMsg}
}

func (h *WebhookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        w.WriteHeader(http.StatusMethodNotAllowed)
        return
    }

    var update Update
    if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
        w.WriteHeader(http.StatusBadRequest)
        return
    }

    ctx := r.Context()

    switch {
    case update.Message != nil && update.Message.From != nil:
        msg := update.Message
        err := h.handleMsg.Execute(ctx, command.MessageInput{
            UserID:   msg.From.ID,
            ChatID:   msg.Chat.ID,
            Username: msg.From.Username,
            Text:     strings.TrimSpace(msg.Text),
        })
        if err != nil {
            log.Printf("[ERROR] handle message: %v", err)
        }

    case update.CallbackQuery != nil:
        cb := update.CallbackQuery
        err := h.handleMsg.Execute(ctx, command.MessageInput{
            UserID: cb.From.ID,
            ChatID: cb.Message.Chat.ID,
            Text:   cb.Data,
        })
        if err != nil {
            log.Printf("[ERROR] handle callback: %v", err)
        }
    }

    w.WriteHeader(http.StatusOK)
}
```

-----

## Main — Wiring (`main.go`)

```go
package main

import (
    "log"
    "net/http"

    "github.com/you/bot-template/internal/application/command"
    "github.com/you/bot-template/internal/domain/fsm"
    "github.com/you/bot-template/internal/infrastructure/config"
    "github.com/you/bot-template/internal/infrastructure/i18n"
    "github.com/you/bot-template/internal/infrastructure/storage/sqlite"
    tg "github.com/you/bot-template/internal/infrastructure/telegram"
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
    userRepo    := sqlite.NewUserRepository(db)

    client := tg.NewClient(cfg.TelegramToken)
    sender := tg.NewSender(client)

    // ============================================
    // 👇 DEFINE YOUR BOT'S CONVERSATION FLOW HERE
    // ============================================
    machine := fsm.NewMachine([]fsm.Transition{
        {From: fsm.StateIdle,         Event: "start",       To: fsm.StateAwaitingLang},
        {From: fsm.StateAwaitingLang, Event: "lang_chosen", To: fsm.StateMainMenu},
        // add more transitions...
    })

    handleMsg := command.NewHandleMessage(sessionRepo, sender, translator, machine)
    webhook   := tg.NewWebhookHandler(handleMsg)

    mux := http.NewServeMux()
    mux.Handle("/webhook", webhook)
    mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("ok"))
    })

    log.Printf("Listening on :%s", cfg.Port)
    log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}
```

-----

## .env.example

```env
TELEGRAM_TOKEN=your_bot_token_here
WEBHOOK_URL=https://your-app.up.railway.app/webhook
PORT=8080
DB_PATH=./bot.db
```

-----

## go.mod

```
module github.com/you/bot-template

go 1.22

require modernc.org/sqlite v1.29.0
```

> `modernc.org/sqlite` — تنها استثنا. CGO-free SQLite. بدون CGO روی هر سیستمی compile میشه.

-----

## Railway Deployment

```bash
# Set in Railway dashboard:
# TELEGRAM_TOKEN, WEBHOOK_URL, DB_PATH=/app/data/bot.db

# After first deploy:
curl "https://api.telegram.org/bot<TOKEN>/setWebhook?url=<WEBHOOK_URL>"

# Verify:
curl "https://api.telegram.org/bot<TOKEN>/getWebhookInfo"
```

> ⚠️ برای production، Railway Volume بساز و DB_PATH رو بهش بده.
> وگرنه با هر redeploy دیتا پاک میشه.

-----

## When You Clone — Checklist

- [ ] Rename module in `go.mod` و همه فایل‌های Go
- [ ] `cp .env.example .env` و مقادیر رو پر کن
- [ ] State های بات خودت رو به `fsm/states.go` اضافه کن
- [ ] Transition ها رو در `main.go` تعریف کن
- [ ] Locale key ها رو به همه `locales/*.json` اضافه کن
- [ ] Use case های جدید در `application/command/` بنویس
- [ ] بعد deploy، webhook ست کن

-----

## Adding a New Conversation Step — Checklist

1. `fsm/states.go` → اضافه کن `StateAwaitingX State = "awaiting_x"`
1. `main.go` → transition اضافه کن
1. `handle_message.go` → `resolveEvent()` رو update کن
1. `handle_message.go` → `respond()` رو update کن
1. همه `locales/*.json` → key های جدید اضافه کن
1. اگه داده جمع میکنی: `session.Set("key", value)` / `session.Get("key")`

-----

## SOLID Compliance

|Principle|Where                                                |
|---------|-----------------------------------------------------|
|**S**    |One file per use case, one purpose per type          |
|**O**    |Add states/transitions without touching existing code|
|**L**    |All repos/ports are interfaces — any impl works      |
|**I**    |`TelegramSender` جدا از سایر concerns                |
|**D**    |Application به interfaces وابسته‌ست، نه concrete types|

-----

## Anti-patterns — NEVER

```go
// ❌ Hardcoded string
sender.SendMessage(ctx, chatID, "خوش آمدی!")

// ✅ همیشه از translator استفاده کن
sender.SendMessage(ctx, chatID, t.T("welcome", lang, map[string]string{"name": username}))

// ❌ Business logic داخل webhook handler
if msg.Text == "/start" { /* logic */ }

// ✅ Handler فقط dispatch میکنه، منطق داخل use case هاست

// ❌ Import infrastructure از application
import "github.com/you/bot-template/internal/infrastructure/telegram"

// ❌ os.Getenv خارج از config.go
token := os.Getenv("TELEGRAM_TOKEN")

// ❌ log.Fatal داخل domain یا application
log.Fatal("something failed")
// ✅ error برگردون، بذار interface layer handle کنه
```