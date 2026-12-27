package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	gameInternalSecretHeader = "X-Game-Internal-Secret"
	defaultGameEnginePort    = "3041"
	defaultGameEngineBin     = "/app/games-engine"
	defaultGameOutboxDir     = "/app/data/games-outbox"
)

// GameEngineRunner supervises the embedded Rust real-time game engine child process
// and hosts a loopback-only callback server so the engine can persist match history
// and query yesterday's champion through Sub2API's PostgreSQL connection pool.
type GameEngineRunner struct {
	repo           GameRepository
	instanceID     string
	internalSecret string
	engineURL      *url.URL
	enginePort     string
	binaryPath     string
	outboxDir      string
	managed        bool

	mu             sync.Mutex
	started        bool
	stopCh         chan struct{}
	doneCh         chan struct{}
	callbackServer *http.Server
	callbackAddr   string
	cmd            *exec.Cmd
}

// NewGameEngineRunner creates a new GameEngineRunner configured from environment variables.
func NewGameEngineRunner(repo GameRepository) *GameEngineRunner {
	secret := strings.TrimSpace(os.Getenv("GAMES_INTERNAL_SECRET"))
	if secret == "" {
		secret = randomGameHex(32)
	}
	instanceID := strings.TrimSpace(os.Getenv("GAMES_INSTANCE_ID"))
	if instanceID == "" {
		instanceID = randomGameHex(16)
	}
	outboxDir := strings.TrimSpace(os.Getenv("GAMES_HISTORY_DIR"))
	if outboxDir == "" {
		outboxDir = defaultGameOutboxDir
	}
	binPath := strings.TrimSpace(os.Getenv("GAMES_ENGINE_BIN"))
	if binPath == "" {
		binPath = defaultGameEngineBin
	}

	rawURL := strings.TrimSpace(os.Getenv("GAMES_ENGINE_URL"))
	managed := false
	port := strings.TrimSpace(os.Getenv("GAMES_ENGINE_PORT"))
	if port == "" {
		port = defaultGameEnginePort
	}
	if rawURL == "" {
		rawURL = "http://127.0.0.1:" + port
		if info, err := os.Stat(binPath); err == nil && !info.IsDir() {
			managed = true
		}
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		parsed, _ = url.Parse("http://127.0.0.1:" + defaultGameEnginePort)
	}

	return &GameEngineRunner{
		repo:           repo,
		instanceID:     instanceID,
		internalSecret: secret,
		engineURL:      parsed,
		enginePort:     port,
		binaryPath:     binPath,
		outboxDir:      outboxDir,
		managed:        managed,
	}
}

func randomGameHex(nBytes int) string {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

// EngineURL returns the internal loopback base URL of the game engine.
func (r *GameEngineRunner) EngineURL() *url.URL {
	return r.engineURL
}

// InternalSecret returns the shared secret used for loopback Go <-> Rust communication.
func (r *GameEngineRunner) InternalSecret() string {
	return r.internalSecret
}

// InstanceID returns the unique process instance ID used to distinguish live vs interrupted matches.
func (r *GameEngineRunner) InstanceID() string {
	return r.instanceID
}

// Managed reports whether Sub2API supervises the local Rust binary itself.
func (r *GameEngineRunner) Managed() bool {
	return r.managed
}

// IsHealthy probes the game engine's /healthz endpoint with a short timeout.
func (r *GameEngineRunner) IsHealthy(ctx context.Context) bool {
	if r.engineURL == nil {
		return false
	}
	reqCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, r.engineURL.String()+"/healthz", nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	return resp.StatusCode == http.StatusOK
}

// Start launches the loopback callback server and, when a local binary is present,
// supervises the Rust game engine child process.
func (r *GameEngineRunner) Start() {
	r.mu.Lock()
	if r.started {
		r.mu.Unlock()
		return
	}
	r.started = true
	r.stopCh = make(chan struct{})
	r.doneCh = make(chan struct{})
	r.mu.Unlock()

	if err := r.startCallbackServer(); err != nil {
		log.Printf("[GamesEngine] failed to start internal callback server: %v", err)
	}

	if !r.managed {
		close(r.doneCh)
		log.Printf("[GamesEngine] external/unmanaged mode (endpoint=%s, bin=%s)", r.engineURL.String(), r.binaryPath)
		return
	}

	if err := os.MkdirAll(r.outboxDir, 0o750); err != nil {
		log.Printf("[GamesEngine] warning: cannot create outbox dir %s: %v", r.outboxDir, err)
	}

	go r.supervise()
}

// Stop gracefully terminates the Rust child process and internal callback server.
func (r *GameEngineRunner) Stop() {
	r.mu.Lock()
	if !r.started {
		r.mu.Unlock()
		return
	}
	stopCh := r.stopCh
	doneCh := r.doneCh
	cbSrv := r.callbackServer
	r.started = false
	r.mu.Unlock()

	select {
	case <-stopCh:
	default:
		close(stopCh)
	}

	r.terminateChild()

	if doneCh != nil {
		select {
		case <-doneCh:
		case <-time.After(5 * time.Second):
		}
	}

	if cbSrv != nil {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = cbSrv.Shutdown(shutdownCtx)
		cancel()
	}
}

func (r *GameEngineRunner) startCallbackServer() error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/internal/events", r.handleInternalEvents)
	mux.HandleFunc("/internal/champion", r.handleInternalChampion)

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	r.mu.Lock()
	r.callbackAddr = "http://" + ln.Addr().String()
	r.callbackServer = srv
	r.mu.Unlock()

	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("[GamesEngine] callback server exited: %v", err)
		}
	}()
	return nil
}

func (r *GameEngineRunner) verifyInternalSecret(req *http.Request) bool {
	got := req.Header.Get(gameInternalSecretHeader)
	return len(got) > 0 && subtle.ConstantTimeCompare([]byte(got), []byte(r.internalSecret)) == 1
}

func (r *GameEngineRunner) handleInternalEvents(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !r.verifyInternalSecret(req) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	body, err := io.ReadAll(io.LimitReader(req.Body, 4<<20))
	if err != nil || !json.Valid(body) {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if err := r.repo.SaveScoredEvents(req.Context(), json.RawMessage(body)); err != nil {
		log.Printf("[GamesEngine] SaveScoredEvents failed: %v", err)
		http.Error(w, "storage error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func (r *GameEngineRunner) handleInternalChampion(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !r.verifyInternalSecret(req) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	raw, err := r.repo.PreviousDayChampion(req.Context())
	if err != nil {
		log.Printf("[GamesEngine] PreviousDayChampion failed: %v", err)
		http.Error(w, "storage error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

func (r *GameEngineRunner) supervise() {
	defer close(r.doneCh)
	backoff := time.Second
	for {
		select {
		case <-r.stopCh:
			return
		default:
		}

		startedAt := time.Now()
		err := r.runOnce()
		select {
		case <-r.stopCh:
			return
		default:
		}

		if time.Since(startedAt) > 15*time.Second {
			backoff = time.Second
		}
		log.Printf("[GamesEngine] process exited (%v), restarting in %s", err, backoff)
		select {
		case <-r.stopCh:
			return
		case <-time.After(backoff):
		}
		if backoff < 15*time.Second {
			backoff *= 2
		}
	}
}

func (r *GameEngineRunner) runOnce() error {
	r.mu.Lock()
	cbAddr := r.callbackAddr
	r.mu.Unlock()

	cmd := exec.Command(r.binaryPath)
	cmd.Dir = filepath.Dir(r.binaryPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(),
		"HOST=127.0.0.1",
		"PORT="+r.enginePort,
		"GAMES_INTERNAL_SECRET="+r.internalSecret,
		"GAMES_CALLBACK_ORIGIN="+cbAddr,
		"GAMES_HISTORY_DIR="+r.outboxDir,
		"GAMES_INSTANCE_ID="+r.instanceID,
	)

	if err := cmd.Start(); err != nil {
		return err
	}

	r.mu.Lock()
	r.cmd = cmd
	r.mu.Unlock()

	log.Printf("[GamesEngine] started pid=%d on 127.0.0.1:%s (callback=%s)", cmd.Process.Pid, r.enginePort, cbAddr)
	err := cmd.Wait()

	r.mu.Lock()
	if r.cmd == cmd {
		r.cmd = nil
	}
	r.mu.Unlock()
	return err
}

func (r *GameEngineRunner) terminateChild() {
	r.mu.Lock()
	cmd := r.cmd
	r.mu.Unlock()
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = cmd.Process.Signal(syscall.SIGTERM)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 30; i++ {
			r.mu.Lock()
			stillRunning := r.cmd == cmd
			r.mu.Unlock()
			if !stillRunning {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		_ = cmd.Process.Kill()
	}()
	<-done
}
