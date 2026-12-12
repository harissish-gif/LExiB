// LexiB — portable offline application for Linear B research.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"linearb/engine"
)

// The web interface is embedded in every build. Dictionary data can be
// supplied locally or embedded in a standalone build using the bundleddata tag.
//
//go:embed web
var bundled embed.FS

const version = "1.6.5-en-public"

func main() {
	if err := run(); err != nil {
		log.Print(err)
		showError("LexiB — Error", err.Error())
		os.Exit(1)
	}
}

func run() error {
	noBrowser := flag.Bool("no-browser", false, "Do not open a browser; print the local session URL")
	port := flag.Int("port", 0, "Local port (0 selects an available port)")
	idle := flag.Duration("idle-timeout", 5*time.Minute, "Exit after no browser/API activity (0 disables)")
	dataDir := flag.String("data-dir", "", "Local dictionary directory (overrides embedded data)")
	showVersion := flag.Bool("version", false, "Print version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println("LexiB", version)
		return nil
	}
	if *port < 0 || *port > 65535 {
		return fmt.Errorf("port must be between 0 and 65535")
	}
	dataFS, err := runtimeData(*dataDir)
	if err != nil {
		return err
	}
	web, err := fs.Sub(bundled, "web")
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:"+strconv.Itoa(*port))
	if err != nil {
		return fmt.Errorf("starting application: %w", err)
	}
	defer listener.Close()
	host := listener.Addr().String()
	origin := "http://" + host
	cookieName := "linearb_session_" + strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	secret := make([]byte, 32)
	if _, err = rand.Read(secret); err != nil {
		return err
	}
	token := hex.EncodeToString(secret)
	url := origin + "/?token=" + token
	var lastActivity atomic.Int64
	lastActivity.Store(time.Now().UnixNano())
	stop := make(chan struct{}, 1)
	requestStop := func() {
		select {
		case stop <- struct{}{}:
		default:
		}
	}
	api := http.NewServeMux()
	jsonReply := func(w http.ResponseWriter, value any) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if err := json.NewEncoder(w).Encode(value); err != nil {
			log.Printf("response interrupted: %v", err)
		}
	}
	var lexicon atomic.Pointer[engine.Engine]
	var loadError atomic.Value
	loadError.Store("")
	// Show the application immediately while its immutable dictionary index is
	// prepared. Only the completed engine is published to HTTP handlers.
	go func() {
		compressed, err := fs.ReadFile(dataFS, "lexicon.json.gz")
		if err != nil {
			loadError.Store("Reading dictionaries: " + err.Error())
			return
		}
		posPackages := [][]byte{}
		for _, name := range []string{"morpheus-pos.json.gz", "lsj-pos.json.gz"} {
			data, posErr := fs.ReadFile(dataFS, name)
			if posErr != nil {
				loadError.Store("Loading grammatical categories: " + posErr.Error())
				return
			}
			posPackages = append(posPackages, data)
		}
		supplement, err := fs.ReadFile(dataFS, "hesychius.json.gz")
		if err != nil {
			loadError.Store("Reading Hesychius: " + err.Error())
			return
		}
		ready, err := engine.NewWithSupplement(compressed, supplement, posPackages...)
		if err != nil {
			loadError.Store("Loading dictionaries: " + err.Error())
			return
		}
		lexicon.Store(ready)
	}()
	loadedEngine := func(w http.ResponseWriter) *engine.Engine {
		if lex := lexicon.Load(); lex != nil {
			return lex
		}
		message := "Dictionaries are loading. Please wait."
		if failed := loadError.Load().(string); failed != "" {
			message = failed
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Retry-After", "1")
		w.WriteHeader(http.StatusServiceUnavailable)
		jsonReply(w, map[string]string{"error": message})
		return nil
	}
	api.HandleFunc("GET /api/meta", func(w http.ResponseWriter, r *http.Request) {
		if lex := lexicon.Load(); lex != nil {
			jsonReply(w, lex.Meta())
		} else if failed := loadError.Load().(string); failed != "" {
			jsonReply(w, map[string]any{"loading": false, "error": failed})
		} else {
			jsonReply(w, map[string]any{"loading": true, "message": "Preparing dictionaries…"})
		}
	})
	api.HandleFunc("GET /api/signs", func(w http.ResponseWriter, r *http.Request) {
		jsonReply(w, engine.Signs())
	})
	api.HandleFunc("GET /api/search", func(w http.ResponseWriter, r *http.Request) {
		lex := loadedEngine(w)
		if lex == nil {
			return
		}
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit < 1 {
			limit = 50
		}
		if limit > 200 {
			limit = 200
		}
		query := r.URL.Query().Get("q")
		if len(query) > 1024 {
			http.Error(w, "Query is too long.", http.StatusBadRequest)
			return
		}
		jsonReply(w, lex.Search(query, limit))
	})
	api.HandleFunc("GET /api/entry", func(w http.ResponseWriter, r *http.Request) {
		lex := loadedEngine(w)
		if lex == nil {
			return
		}
		id := r.URL.Query().Get("id")
		if len(id) > 1024 {
			http.Error(w, "Invalid identifier.", http.StatusBadRequest)
			return
		}
		jsonReply(w, lex.Entry(id))
	})
	// Avoid an accidental queue of expensive analyses when the button is clicked
	// repeatedly. The engine is read-only after initialization.
	analyses := make(chan struct{}, 2)
	var recoveryCache analysisCache
	api.HandleFunc("POST /api/analyze", func(w http.ResponseWriter, r *http.Request) {
		lex := loadedEngine(w)
		if lex == nil {
			return
		}
		select {
		case analyses <- struct{}{}:
			defer func() { <-analyses }()
		default:
			http.Error(w, "Wait for the current analysis to finish.", http.StatusTooManyRequests)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		var req engine.AnalyzeRequest
		if err := decoder.Decode(&req); err != nil {
			http.Error(w, "Invalid JSON input.", http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			http.Error(w, "Expected exactly one JSON object.", http.StatusBadRequest)
			return
		}
		if len(req.Input) > 200000 {
			http.Error(w, "Text is too long. Analyze smaller excerpts.", http.StatusRequestEntityTooLarge)
			return
		}
		if !engine.RequestUsesRecovery(req) {
			result := lex.AnalyzeContext(r.Context(), req)
			if r.Context().Err() == nil {
				jsonReply(w, result)
			}
			return
		}
		// A fixed missing sign expands to the active sign inventory. Exporting
		// another page must not run those same full dictionary checks again.
		key := analysisCacheKey(req)
		fullExport := r.URL.Query().Get("full") == "1"
		if result, ok := recoveryCache.get(key); ok {
			if fullExport {
				jsonReply(w, result)
			} else {
				jsonReply(w, engine.PaginateRecoveryResult(result, req.Options))
			}
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
		defer cancel()
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(10*time.Minute + 5*time.Second))
		result := lex.AnalyzeFullContext(ctx, req)
		if r.Context().Err() != nil {
			return
		}
		if ctx.Err() != nil {
			http.Error(w, "Analysis did not finish within ten minutes. Try one term at a time or restrict parts of speech.", http.StatusRequestTimeout)
			return
		}
		recoveryCache.put(key, result)
		if fullExport {
			jsonReply(w, result)
		} else {
			jsonReply(w, engine.PaginateRecoveryResult(result, req.Options))
		}
	})
	api.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) {
		jsonReply(w, map[string]any{"ok": true, "version": version})
	})
	api.HandleFunc("POST /api/quit", func(w http.ResponseWriter, r *http.Request) {
		jsonReply(w, map[string]bool{"ok": true})
		requestStop()
	})
	api.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	api.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed.", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "." || name == "" {
			name = "index.html"
		}
		if !fs.ValidPath(name) || strings.HasPrefix(name, ".") {
			http.NotFound(w, r)
			return
		}
		f, err := web.Open(name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		body, err := io.ReadAll(f)
		if err != nil {
			http.Error(w, "Unable to read the file.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Cache-Control", "private, max-age=3600")
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
	})
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; font-src 'self'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		if r.Host != host {
			http.Error(w, "Local session only.", http.StatusForbidden)
			return
		}
		if value := r.Header.Get("Origin"); value != "" && value != origin {
			http.Error(w, "Invalid origin.", http.StatusForbidden)
			return
		}
		valid := func(value string) bool {
			return subtle.ConstantTimeCompare([]byte(value), []byte(token)) == 1
		}
		if r.Method == http.MethodGet && r.URL.Path == "/" && valid(r.URL.Query().Get("token")) {
			http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			w.Header().Set("Cache-Control", "no-store")
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		authorized := valid(r.Header.Get("X-App-Token"))
		if cookie, err := r.Cookie(cookieName); err == nil {
			authorized = authorized || valid(cookie.Value)
		}
		if !authorized {
			http.Error(w, "Session unavailable. Reopen the application.", http.StatusForbidden)
			return
		}
		lastActivity.Store(time.Now().UnixNano())
		api.ServeHTTP(w, r)
	})
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 2 * time.Minute, IdleTimeout: 90 * time.Second}
	serveError := make(chan error, 1)
	go func() { serveError <- server.Serve(listener) }()
	if *noBrowser {
		fmt.Println(url)
	} else {
		if err := openBrowser(url); err != nil {
			showError("LexiB", "Open this address in your browser:\n\n"+url)
		}
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt)
	defer signal.Stop(signals)
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			return server.Shutdown(ctx)
		case <-signals:
			requestStop()
		case err := <-serveError:
			if err == http.ErrServerClosed {
				return nil
			}
			return err
		case <-ticker.C:
			if *idle > 0 && len(analyses) == 0 && time.Since(time.Unix(0, lastActivity.Load())) > *idle {
				requestStop()
			}
		}
	}
}
