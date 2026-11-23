package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	_ "modernc.org/sqlite"

	"go.mau.fi/whatsmeow"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/proto/waE2E"
	waStore "go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

var nonDigits = regexp.MustCompile(`\D`)

type gateway struct {
	client             *whatsmeow.Client
	state              *stateStore
	ai                 *aiClassifier
	excludedPhones     map[string]struct{}
	exclusionInvalid   bool
	token              string
	ready              chan struct{}
	incoming           chan *events.Message
	autoStatus         bool
	statusGroupJID     types.JID
	statusCaption      string
	statusRetryCaption string
	statusPolicyDelay  time.Duration
	statusMediaTimeout time.Duration
	statusMu           sync.Mutex
	statusPending      map[string]*pendingStatusMedia
	statusRetryMu      sync.Mutex
	statusRetrying     map[string]struct{}
	statusPublishMu    sync.Mutex
	statusManualMu     sync.Mutex
	quickReplyTests    sync.Map
	paired             atomic.Bool
	online             atomic.Bool
}

type response struct {
	OK      bool   `json:"ok"`
	Status  string `json:"status,omitempty"`
	Message string `json:"message,omitempty"`
	Code    string `json:"code,omitempty"`
	ID      string `json:"id,omitempty"`
	Error   string `json:"error,omitempty"`
}

func main() {
	configureAndroidDNS()
	dataDir := getenv("WAGW_DATA_DIR", filepath.Join(userHome(), ".wagw"))
	listenAddr := getenv("WAGW_LISTEN", "127.0.0.1:21465")
	token := strings.TrimSpace(os.Getenv("WAGW_TOKEN"))
	if token == "" {
		log.Fatal("WAGW_TOKEN is required")
	}
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	dsn := "file:" + filepath.Join(dataDir, "session.db") + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	container, err := sqlstore.New(ctx, "sqlite", dsn, nil)
	if err != nil {
		log.Fatalf("open session database: %v", err)
	}
	defer container.Close()
	state, err := openStateStore(ctx, filepath.Join(dataDir, "state.db"))
	if err != nil {
		log.Fatalf("open gateway state: %v", err)
	}
	defer state.Close()
	device, err := container.GetFirstDevice(ctx)
	if err != nil {
		log.Fatalf("load session: %v", err)
	}

	deviceName := getenv("WAGW_DEVICE_NAME", "YoAndroidGateway")
	autoStatus := strings.EqualFold(strings.TrimSpace(os.Getenv("WAGW_AUTO_STATUS")), "true")
	statusGroupJID := types.JID{}
	if configuredJID := strings.TrimSpace(os.Getenv("WAGW_STATUS_GROUP_JID")); configuredJID != "" {
		statusGroupJID, err = types.ParseJID(configuredJID)
		if err != nil || statusGroupJID.Server != types.GroupServer {
			log.Fatalf("WAGW_STATUS_GROUP_JID must be a valid group JID ending in @g.us")
		}
	}
	if autoStatus && statusGroupJID.IsEmpty() {
		log.Fatal("WAGW_AUTO_STATUS=true requires WAGW_STATUS_GROUP_JID")
	}
	statusDelaySeconds, delayErr := strconv.Atoi(getenv("WAGW_STATUS_POLICY_DELAY_SECONDS", "3"))
	if autoStatus && (delayErr != nil || statusDelaySeconds < 1 || statusDelaySeconds > 300) {
		log.Fatal("WAGW_STATUS_POLICY_DELAY_SECONDS must be 1–300")
	}
	ai := loadAIClassifier(dataDir)
	excludedPhones, exclusionErr := parseExcludedPhones(os.Getenv("WAGW_AUTOREPLY_EXCLUDE_PHONES"))
	if exclusionErr != nil {
		log.Printf("auto-reply disabled: invalid WAGW_AUTOREPLY_EXCLUDE_PHONES; use comma-separated international phone numbers")
	} else if len(excludedPhones) > 0 {
		log.Printf("auto-reply exclusions loaded: %d phone(s)", len(excludedPhones))
	}
	waStore.DeviceProps.Os = proto.String(deviceName)
	g := &gateway{
		client:             whatsmeow.NewClient(device, nil),
		state:              state,
		ai:                 ai,
		excludedPhones:     excludedPhones,
		exclusionInvalid:   exclusionErr != nil,
		token:              token,
		ready:              make(chan struct{}),
		incoming:           make(chan *events.Message, 64),
		autoStatus:         autoStatus,
		statusGroupJID:     statusGroupJID,
		statusCaption:      getenv("WAGW_STATUS_CAPTION", "Dibagikan otomatis melalui YogiWaGateway."),
		statusRetryCaption: getenv("WAGW_STATUS_RETRY_CAPTION", "Berhasil diposting setelah percobaan ulang karena kendala jaringan — YogiWaGateway."),
		statusPolicyDelay:  time.Duration(statusDelaySeconds) * time.Second,
		statusMediaTimeout: 5 * time.Minute,
		statusPending:      make(map[string]*pendingStatusMedia),
		statusRetrying:     make(map[string]struct{}),
	}
	if autoStatus {
		log.Printf("auto-status enabled for group %s", statusGroupJID)
	}
	g.paired.Store(device.ID != nil)
	g.client.AddEventHandler(g.handleEvent)
	go g.runAutoReplyWorker()

	if device.ID == nil {
		qr, err := g.client.GetQRChannel(ctx)
		if err != nil {
			log.Fatalf("prepare pairing: %v", err)
		}
		go func() {
			first := true
			for item := range qr {
				if first {
					close(g.ready)
					first = false
				}
				if item.Event != "code" {
					log.Printf("pairing event: %s", item.Event)
				}
			}
		}()
	} else {
		close(g.ready)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", g.health)
	mux.HandleFunc("GET /api/status", g.auth(g.status))
	mux.HandleFunc("POST /api/pair", g.auth(g.pair))
	mux.HandleFunc("POST /api/send", g.auth(g.send))
	mux.HandleFunc("POST /api/test-list", g.auth(g.testList))
	mux.HandleFunc("POST /api/test-quick-reply", g.auth(g.testQuickReply))
	mux.HandleFunc("POST /api/test-ai", g.auth(g.testAIReply))
	mux.HandleFunc("POST /api/reset-replies", g.auth(g.resetReplies))
	mux.HandleFunc("POST /api/post-previous", g.auth(g.postPrevious))
	mux.HandleFunc("POST /api/test-video-group", g.auth(g.testVideoGroup))
	mux.HandleFunc("POST /api/retry-video-group", g.auth(g.retryVideoGroup))
	mux.HandleFunc("GET /api/groups", g.auth(g.groups))
	mux.HandleFunc("POST /api/group-info", g.auth(g.groupInfo))
	mux.HandleFunc("POST /api/group-link", g.auth(g.groupFromLink))
	mux.HandleFunc("POST /api/logout", g.auth(g.logout))
	server := &http.Server{Addr: listenAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("listen on %s: %v", listenAddr, err)
	}

	go func() {
		log.Printf("WA Gateway listening on http://%s", listenAddr)
		if serveErr := server.Serve(listener); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			log.Fatalf("HTTP server: %v", serveErr)
		}
	}()

	connectCtx, cancelConnect := context.WithCancel(context.Background())
	defer cancelConnect()
	go g.connectWhatsApp(connectCtx)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
	g.client.Disconnect()
}

// connectWhatsApp retries initial connection failures without taking down the
// local API. whatsmeow handles reconnects after an established connection.
func (g *gateway) connectWhatsApp(ctx context.Context) {
	delay := time.Second
	const maxDelay = 30 * time.Second
	for {
		if err := g.client.Connect(); err != nil {
			g.online.Store(false)
			log.Printf("connect WhatsApp failed; retrying in %s: %v", delay, err)
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			if delay < maxDelay {
				delay *= 2
				if delay > maxDelay {
					delay = maxDelay
				}
			}
			continue
		}
		log.Printf("WhatsApp connection attempt started")
		return
	}
}

func (g *gateway) handleEvent(evt any) {
	switch event := evt.(type) {
	case *events.Connected:
		g.online.Store(true)
		if g.client.Store.ID != nil {
			g.paired.Store(true)
		}
	case *events.PairSuccess:
		g.paired.Store(true)
	case *events.Disconnected:
		g.online.Store(false)
	case *events.LoggedOut:
		g.online.Store(false)
		g.paired.Store(false)
	case *events.Receipt:
		for _, messageID := range event.MessageIDs {
			if target, ok := g.quickReplyTests.Load(string(messageID)); ok {
				log.Printf("quick-reply test receipt: id=%s recipient=%s type=%s", messageID, target, event.Type)
				if event.Type == types.ReceiptTypeRead {
					g.quickReplyTests.Delete(string(messageID))
				}
			}
		}
	case *events.Message:
		select {
		case g.incoming <- event:
		default:
			log.Printf("auto-reply queue full; dropping message %s", event.Info.ID)
		}
	}
}

func (g *gateway) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		provided := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if len(provided) != len(g.token) || subtle.ConstantTimeCompare([]byte(provided), []byte(g.token)) != 1 {
			writeJSON(w, http.StatusUnauthorized, response{OK: false, Error: "unauthorized"})
			return
		}
		next(w, r)
	}
}

func (g *gateway) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, response{OK: true, Status: "running"})
}

func (g *gateway) status(w http.ResponseWriter, _ *http.Request) {
	status := "unpaired"
	if g.paired.Load() {
		status = "disconnected"
	}
	if g.online.Load() && g.paired.Load() {
		status = "connected"
	}
	writeJSON(w, http.StatusOK, response{OK: true, Status: status})
}

func (g *gateway) pair(w http.ResponseWriter, r *http.Request) {
	if g.client.Store.ID != nil {
		writeJSON(w, http.StatusConflict, response{OK: false, Error: "already paired; logout first"})
		return
	}
	var req struct {
		Phone string `json:"phone"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: err.Error()})
		return
	}
	phone := nonDigits.ReplaceAllString(req.Phone, "")
	if len(phone) < 7 || strings.HasPrefix(phone, "0") {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: "use international format, e.g. 628123456789"})
		return
	}
	select {
	case <-g.ready:
	case <-time.After(30 * time.Second):
		writeJSON(w, http.StatusServiceUnavailable, response{OK: false, Error: "WhatsApp pairing connection is not ready; check yogiwa logs for a connection or DNS error"})
		return
	case <-r.Context().Done():
		return
	}
	code, err := g.client.PairPhone(r.Context(), phone, true, whatsmeow.PairClientChrome, "Chrome (Linux)")
	if err != nil {
		log.Printf("pair phone failed: %v", err)
		writeJSON(w, http.StatusBadGateway, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, response{OK: true, Code: code, Message: "enter this code in WhatsApp Linked devices"})
}

func (g *gateway) send(w http.ResponseWriter, r *http.Request) {
	if !g.online.Load() || g.client.Store.ID == nil {
		writeJSON(w, http.StatusServiceUnavailable, response{OK: false, Error: "WhatsApp is not connected"})
		return
	}
	var req struct {
		Phone   string `json:"phone"`
		Message string `json:"message"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: err.Error()})
		return
	}
	phone := nonDigits.ReplaceAllString(req.Phone, "")
	if len(phone) < 7 || strings.TrimSpace(req.Message) == "" {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: "phone and message are required"})
		return
	}
	resp, err := g.client.SendMessage(r.Context(), types.NewJID(phone, types.DefaultUserServer), &waE2E.Message{Conversation: proto.String(req.Message)})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, response{OK: true, Status: "sent", ID: resp.ID})
}

func (g *gateway) testList(w http.ResponseWriter, r *http.Request) {
	if !g.online.Load() || g.client.Store.ID == nil {
		writeJSON(w, http.StatusServiceUnavailable, response{OK: false, Error: "WhatsApp is not connected"})
		return
	}
	var req struct {
		Phone string `json:"phone"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: err.Error()})
		return
	}
	phone := nonDigits.ReplaceAllString(req.Phone, "")
	if len(phone) < 7 || strings.HasPrefix(phone, "0") {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: "use international format, e.g. 628123456789"})
		return
	}
	target := types.NewJID(phone, types.DefaultUserServer)
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	_, err := g.client.SendMessage(ctx, target, buildTestListMessage())
	if err == nil {
		writeJSON(w, http.StatusOK, response{OK: true, Status: "list_sent", Message: "list message sent; check the recipient WhatsApp"})
		return
	}
	log.Printf("test list send to %s failed, sending text fallback: %v", target, err)
	fallback := "Halo 👋 Ini tes auto-reply YogiWaGateway.\n\nPilih topik dengan membalas angka:\n1 — Penting / mendesak\n2 — Tinggalkan pesan\n3 — Sekadar info"
	if _, fallbackErr := g.client.SendMessage(ctx, target, &waE2E.Message{Conversation: proto.String(fallback)}); fallbackErr != nil {
		writeJSON(w, http.StatusBadGateway, response{OK: false, Error: fmt.Sprintf("list send failed: %v; fallback send failed: %v", err, fallbackErr)})
		return
	}
	writeJSON(w, http.StatusOK, response{OK: true, Status: "fallback_sent", Message: "list send failed; text fallback sent", Error: err.Error()})
}

func (g *gateway) testQuickReply(w http.ResponseWriter, r *http.Request) {
	if !g.online.Load() || g.client.Store.ID == nil {
		writeJSON(w, http.StatusServiceUnavailable, response{OK: false, Error: "WhatsApp is not connected"})
		return
	}
	var req struct {
		Phone string `json:"phone"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: err.Error()})
		return
	}
	phone := nonDigits.ReplaceAllString(req.Phone, "")
	if len(phone) < 7 || strings.HasPrefix(phone, "0") {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: "use international format, e.g. 628123456789"})
		return
	}
	target := types.NewJID(phone, types.DefaultUserServer)
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	messageID := g.client.GenerateMessageID()
	g.quickReplyTests.Store(string(messageID), target.String())
	_, err := g.sendQuickReplyWithID(ctx, target, messageID)
	if err != nil {
		g.quickReplyTests.Delete(string(messageID))
		log.Printf("test quick-reply send to %s failed, sending text fallback: %v", target, err)
		fallbackResp, fallbackErr := g.client.SendMessage(ctx, target, &waE2E.Message{Conversation: proto.String(defaultAutoReplyMessage)})
		if fallbackErr != nil {
			writeJSON(w, http.StatusBadGateway, response{OK: false, Error: fmt.Sprintf("quick-reply send failed: %v; fallback send failed: %v", err, fallbackErr)})
			return
		}
		writeJSON(w, http.StatusOK, response{OK: true, Status: "fallback_sent", Message: "quick-reply failed; regular auto-reply sent", ID: string(fallbackResp.ID), Error: err.Error()})
		return
	}
	time.AfterFunc(10*time.Minute, func() { g.quickReplyTests.Delete(string(messageID)) })
	log.Printf("quick-reply test accepted by WhatsApp: recipient=%s id=%s; server acceptance does not guarantee recipient rendering", target, messageID)
	if saveErr := g.state.recordQuickReply(ctx, string(messageID), target.ToNonAD().String(), time.Now()); saveErr != nil {
		log.Printf("save test quick-reply provenance failed: %v", saveErr)
	}
	writeJSON(w, http.StatusOK, response{OK: true, Status: "server_accepted", Message: "WhatsApp accepted the send request; check recipient display and delivery/read receipt", ID: string(messageID)})
}

func (g *gateway) testAIReply(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Message string `json:"message"`
		Choice  string `json:"choice"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: err.Error()})
		return
	}
	if len([]rune(req.Message)) > aiMaxInputRunes || (strings.TrimSpace(req.Message) == "" && req.Choice == "") {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: "message is empty or too long"})
		return
	}
	if req.Choice != "" && req.Choice != "priority_urgent" && req.Choice != "leave_message" {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: "invalid choice"})
		return
	}
	var fallback string
	if req.Choice != "" {
		fallback = buttonFallback(req.Choice, req.Message)
	} else {
		var quick bool
		fallback, _, quick = autoReplyFor(req.Message)
		if quick {
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "mode": "quick_reply", "message": "Sapaan ambigu: gateway akan mengirim tombol Penting / Mendesak dan Tinggalkan Pesan", "footer": strings.Trim(autoReplySignature, "_")})
			return
		}
	}
	reply, mode := fallback, "local_fallback"
	if g.ai != nil && normalizeText(req.Message) != "ping" {
		ctx, cancel := context.WithTimeout(r.Context(), autoReplyTimeout)
		defer cancel()
		allowed, err := g.state.claimAIRequest(ctx, time.Now(), g.ai.dailyLimit)
		if err == nil && allowed {
			draft, usage, err := g.ai.generateReply(ctx, req.Message, req.Choice)
			if err != nil {
				log.Printf("AI preview failed; using local reply: %v", err)
			} else {
				reply, mode = formatAIReply(draft, usage), "ai_reply"
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "mode": mode, "reply": reply, "whatsapp_sent": false})
}

func (g *gateway) resetReplies(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Scope string `json:"scope"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: err.Error()})
		return
	}
	if req.Scope != "all" {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: "scope must be all"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	counts, err := g.state.resetReplyState(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, response{OK: false, Error: "failed to reset reply state"})
		return
	}
	log.Printf("reply test state reset: daily_replies=%d button_followups=%d quick_reply_messages=%d ai_daily_requests=%d", counts["daily_replies"], counts["button_followups"], counts["quick_reply_messages"], counts["ai_daily_requests"])
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "status": "reply_state_reset", "cleared": counts, "session_preserved": true, "status_history_preserved": true})
}

func buildAutoReplyQuickReplyMessage() *waE2E.Message {
	params := func(label, id string) string {
		encoded, _ := json.Marshal(map[string]string{"display_text": label, "id": id})
		return string(encoded)
	}
	version := int32(3)
	return &waE2E.Message{
		InteractiveMessage: &waE2E.InteractiveMessage{
			Header: &waE2E.InteractiveMessage_Header{Title: proto.String("Halo 👋")},
			Body:   &waE2E.InteractiveMessage_Body{Text: proto.String("Pesanmu sudah masuk. Aku mungkin belum bisa membalas sekarang. Pilih salah satu opsi berikut:")},
			Footer: &waE2E.InteractiveMessage_Footer{Text: proto.String("Auto-reply dari Custom Android AI Server by YogiAW")},
			InteractiveMessage: &waE2E.InteractiveMessage_NativeFlowMessage_{
				NativeFlowMessage: &waE2E.InteractiveMessage_NativeFlowMessage{
					MessageVersion: &version,
					Buttons: []*waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
						{Name: proto.String("quick_reply"), ButtonParamsJSON: proto.String(params("Penting / Mendesak", "priority_urgent"))},
						{Name: proto.String("quick_reply"), ButtonParamsJSON: proto.String(params("Tinggalkan Pesan", "leave_message"))},
					},
				},
			},
		},
	}
}

func (g *gateway) sendQuickReply(ctx context.Context, target types.JID) (whatsmeow.SendResponse, error) {
	return g.sendQuickReplyWithID(ctx, target, g.client.GenerateMessageID())
}

func (g *gateway) sendQuickReplyWithID(ctx context.Context, target types.JID, messageID types.MessageID) (whatsmeow.SendResponse, error) {
	bizNodes, err := quickReplyBizNodes()
	if err != nil {
		return whatsmeow.SendResponse{}, fmt.Errorf("generate quick-reply metadata: %w", err)
	}
	return g.client.SendMessage(ctx, target, buildAutoReplyQuickReplyMessage(), whatsmeow.SendRequestExtra{
		ID:              messageID,
		AdditionalNodes: &bizNodes,
	})
}

func quickReplyBizNodes() ([]waBinary.Node, error) {
	decisionID := make([]byte, 20)
	if _, err := rand.Read(decisionID); err != nil {
		return nil, err
	}
	nodes := []waBinary.Node{{
		Tag: "biz",
		Attrs: waBinary.Attrs{
			"actual_actors":   "2",
			"host_storage":    "2",
			"privacy_mode_ts": time.Now().Unix(),
		},
		Content: []waBinary.Node{
			{
				Tag:   "interactive",
				Attrs: waBinary.Attrs{"type": "native_flow", "v": "1"},
				Content: []waBinary.Node{{
					Tag:   "native_flow",
					Attrs: waBinary.Attrs{"v": "9", "name": "mixed"},
				}},
			},
			{
				Tag:   "quality_control",
				Attrs: waBinary.Attrs{"decision_id": hex.EncodeToString(decisionID), "source_type": "third_party"},
				Content: []waBinary.Node{{
					Tag:   "decision_source",
					Attrs: waBinary.Attrs{"value": "df"},
				}},
			},
		},
	}}
	return nodes, nil
}

func buildTestListMessage() *waE2E.Message {
	listType := waE2E.ListMessage_SINGLE_SELECT
	return &waE2E.Message{ListMessage: &waE2E.ListMessage{
		Title:       proto.String("Pilih topik"),
		Description: proto.String("Tes list message YogiWaGateway"),
		ButtonText:  proto.String("Klik di sini"),
		ListType:    &listType,
		Sections: []*waE2E.ListMessage_Section{{
			Title: proto.String("Auto-reply"),
			Rows: []*waE2E.ListMessage_Row{
				{Title: proto.String("Penting / mendesak"), Description: proto.String("Pesan perlu diperhatikan segera"), RowID: proto.String("priority_urgent")},
				{Title: proto.String("Tinggalkan pesan"), Description: proto.String("Saya akan membaca saat sempat"), RowID: proto.String("leave_message")},
				{Title: proto.String("Sekadar info"), Description: proto.String("Tidak perlu tindak lanjut khusus"), RowID: proto.String("just_info")},
			},
		}},
	}}
}

func (g *gateway) groups(w http.ResponseWriter, r *http.Request) {
	if !g.online.Load() || g.client.Store.ID == nil {
		writeJSON(w, http.StatusServiceUnavailable, response{OK: false, Error: "WhatsApp is not connected"})
		return
	}
	// Joined group discovery can be slow on accounts with many groups because
	// WhatsApp returns group metadata and participants in the same response.
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	groups, err := g.client.GetJoinedGroups(ctx)
	if err != nil {
		log.Printf("list joined groups failed: %v", err)
		writeJSON(w, http.StatusBadGateway, response{OK: false, Error: err.Error()})
		return
	}
	type groupItem struct {
		JID  string `json:"jid"`
		Name string `json:"name"`
	}
	items := make([]groupItem, 0, len(groups))
	for _, group := range groups {
		items = append(items, groupItem{JID: group.JID.String(), Name: group.Name})
	}
	writeJSON(w, http.StatusOK, struct {
		OK     bool        `json:"ok"`
		Groups []groupItem `json:"groups"`
	}{OK: true, Groups: items})
}

func (g *gateway) groupFromLink(w http.ResponseWriter, r *http.Request) {
	if !g.online.Load() || g.client.Store.ID == nil {
		writeJSON(w, http.StatusServiceUnavailable, response{OK: false, Error: "WhatsApp is not connected"})
		return
	}
	var req struct {
		Link string `json:"link"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: err.Error()})
		return
	}
	if strings.TrimSpace(req.Link) == "" {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: "group invite link is required"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	group, err := g.client.GetGroupInfoFromLink(ctx, req.Link)
	if err != nil {
		log.Printf("resolve group link failed: %v", err)
		writeJSON(w, http.StatusBadGateway, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, struct {
		OK   bool   `json:"ok"`
		JID  string `json:"jid"`
		Name string `json:"name"`
	}{OK: true, JID: group.JID.String(), Name: group.Name})
}

func (g *gateway) groupInfo(w http.ResponseWriter, r *http.Request) {
	if !g.online.Load() || g.client.Store.ID == nil {
		writeJSON(w, http.StatusServiceUnavailable, response{OK: false, Error: "WhatsApp is not connected"})
		return
	}
	var req struct {
		JID string `json:"jid"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: err.Error()})
		return
	}
	jid, err := types.ParseJID(strings.TrimSpace(req.JID))
	if err != nil || jid.Server != types.GroupServer {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: "valid group JID ending in @g.us is required"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	group, err := g.client.GetGroupInfo(ctx, jid)
	if err != nil {
		log.Printf("get group info for %s failed: %v", jid, err)
		writeJSON(w, http.StatusBadGateway, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, struct {
		OK       bool   `json:"ok"`
		JID      string `json:"jid"`
		Name     string `json:"name"`
		Announce bool   `json:"announce_only"`
	}{OK: true, JID: group.JID.String(), Name: group.Name, Announce: group.IsAnnounce})
}

func (g *gateway) logout(w http.ResponseWriter, r *http.Request) {
	if g.client.Store.ID == nil {
		g.paired.Store(false)
		writeJSON(w, http.StatusOK, response{OK: true, Status: "already logged out"})
		return
	}
	if !g.client.IsConnected() {
		if err := g.clearLocalSession(r.Context()); err != nil {
			writeJSON(w, http.StatusInternalServerError, response{OK: false, Error: "WhatsApp is disconnected and clearing the local session failed: " + err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, response{OK: true, Status: "local session cleared", Message: "Gateway credentials were removed locally. If this device still appears in WhatsApp Linked devices, remove it from your primary phone while online."})
		return
	}
	if err := g.client.Logout(r.Context()); err != nil {
		if !g.client.IsConnected() {
			if clearErr := g.clearLocalSession(r.Context()); clearErr == nil {
				writeJSON(w, http.StatusOK, response{OK: true, Status: "local session cleared", Message: "WhatsApp disconnected during logout, so gateway credentials were removed locally. If this device still appears in WhatsApp Linked devices, remove it from your primary phone while online."})
				return
			} else {
				writeJSON(w, http.StatusInternalServerError, response{OK: false, Error: fmt.Sprintf("logout failed: %v; clearing the local session also failed: %v", err, clearErr)})
				return
			}
		}
		writeJSON(w, http.StatusBadGateway, response{OK: false, Error: err.Error()})
		return
	}
	g.paired.Store(false)
	g.online.Store(false)
	writeJSON(w, http.StatusOK, response{OK: true, Status: "logged out", Message: "restart service before pairing again"})
}

func (g *gateway) clearLocalSession(ctx context.Context) error {
	g.client.Disconnect()
	if err := g.client.Store.Delete(ctx); err != nil {
		return err
	}
	g.paired.Store(false)
	g.online.Store(false)
	return nil
}

func decodeJSON(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func getenv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func userHome() string {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	return home
}
