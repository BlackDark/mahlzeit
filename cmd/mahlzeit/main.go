// Command mahlzeit runs the meal allowance server and its maintenance tasks.
//
//	mahlzeit [serve]      run the server
//	mahlzeit openapi      print the OpenAPI document
//	mahlzeit backup DIR   write a consistent backup to DIR
//	mahlzeit backup --keep N DIR
//	                      write a backup to DIR/<UTC time>, keep the newest N there
//	mahlzeit verify       check checksums of receipts and reports
//	mahlzeit revoke-tokens
//	                      delete every agent token and session (after a restore)
//	mahlzeit check folder show what the next folder import would do
//	mahlzeit check ai FILE
//	                      read one receipt file without storing it
//	mahlzeit healthcheck  ask the running server whether it is healthy
//	mahlzeit version      print the version
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/blackdark/mahlzeit/internal/api"
	"github.com/blackdark/mahlzeit/internal/app"
	"github.com/blackdark/mahlzeit/internal/db"
	"github.com/blackdark/mahlzeit/internal/export"
	"github.com/blackdark/mahlzeit/internal/extract"
	"github.com/blackdark/mahlzeit/internal/folderimport"
	"github.com/blackdark/mahlzeit/internal/mailimport"
	"github.com/blackdark/mahlzeit/web"
	_ "time/tzdata" // the image has no time zone files for MAHLZEIT_TIME_ZONE
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	var err error
	switch cmd {
	case "serve":
		err = serve()
	case "openapi":
		err = printOpenAPI()
	case "backup":
		err = backup(os.Args[2:])
	case "verify":
		err = verify()
	case "revoke-tokens":
		err = revokeTokens()
	case "check":
		err = check(os.Args[2:])
	case "healthcheck":
		err = healthcheck()
	case "version", "--version":
		fmt.Println(version)
	default:
		err = fmt.Errorf("unknown command %q", cmd)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func logger(cfg *Config) *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
}

func openDB(ctx context.Context, cfg *Config) (*sql.DB, error) {
	return db.Open(ctx, filepath.Join(cfg.DataDir, "mahlzeit.db"))
}

func serve() error {
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}
	log := logger(cfg)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := os.MkdirAll(cfg.DataDir, 0o750); err != nil {
		return err
	}
	conn, err := openDB(ctx, cfg)
	if err != nil {
		return err
	}
	defer conn.Close()
	fontDir, err := os.MkdirTemp("", "mahlzeit-fonts-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(fontDir)
	if err := export.ExtractFonts(fontDir); err != nil {
		return err
	}
	reader := newReader(cfg.Extract)
	a, err := app.New(conn, app.Config{DataDir: cfg.DataDir, Typst: cfg.Typst, FontDir: fontDir, MaxUploadBytes: cfg.MaxUploadBytes, MaxPixels: cfg.MaxPixels, MaxPDFPages: cfg.MaxPDFPages, TimeZone: cfg.TimeZone, ReaderLabel: cfg.Extract.Label(), ReaderInfo: cfg.Extract.Info()}, log, reader)
	if err != nil {
		return err
	}
	if err := configureConnections(cfg, a, reader); err != nil {
		return err
	}
	go a.RunExtraction(ctx)
	if cfg.Mail != nil {
		go mailimport.Run(ctx, *cfg.Mail, a, log)
	}
	if cfg.Folder != nil {
		go folderimport.Run(ctx, *cfg.Folder, a, log)
	}
	if err := ensureSetupToken(ctx, a, cfg, log); err != nil {
		return err
	}
	handler := api.New(a, api.Config{BaseURL: cfg.BaseURL, SecureCookies: cfg.SecureCookies, SetupToken: cfg.SetupToken, PasswordEnabled: cfg.PasswordLogin, OIDC: cfg.OIDC, Version: version}, log, web.Handler())
	srv := &http.Server{Addr: cfg.Listen, Handler: handler, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 2 * time.Minute, WriteTimeout: 5 * time.Minute, IdleTimeout: 2 * time.Minute}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	mailbox, folder := "off", "off"
	if cfg.Mail != nil {
		mailbox = fmt.Sprintf("%s@%s/%s", cfg.Mail.Username, cfg.Mail.Host, cfg.Mail.Folder)
	}
	if cfg.Folder != nil {
		folder = folderimport.Redact(cfg.Folder.URL)
	}
	log.Info("listening", "addr", cfg.Listen, "version", version, "password", cfg.PasswordLogin, "oidc", cfg.OIDC != nil,
		"reader", cfg.Extract.Label(), "mail", mailbox, "folder", folder)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// ensureSetupToken writes a one-time token file when no account exists,
// password login (which setup needs) is on and the operator did not supply
// MAHLZEIT_SETUP_TOKEN.
func ensureSetupToken(ctx context.Context, a *app.App, cfg *Config, log *slog.Logger) error {
	if !cfg.PasswordLogin || cfg.SetupToken != "" {
		return nil
	}
	needs, err := a.NeedsSetup(ctx)
	if err != nil || !needs {
		return err
	}
	cfg.SetupToken = randomToken()
	p := filepath.Join(cfg.DataDir, "setup-token")
	if err := os.WriteFile(p, []byte(cfg.SetupToken+"\n"), 0o600); err != nil {
		return err
	}
	log.Warn("no account yet: the setup token was written to a file", "path", p)
	return nil
}

func printOpenAPI() error {
	b, err := json.MarshalIndent(api.NewForSpec(version).OpenAPI(), "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

// backup writes a consistent SQLite copy (VACUUM INTO) and copies the
// referenced files. Run it while the server is running or stopped.
func backup(args []string) error {
	const usage = "usage: mahlzeit backup DIR | mahlzeit backup --keep N DIR"
	flags := flag.NewFlagSet("backup", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	keep := flags.Int("keep", 0, "")
	if err := flags.Parse(args); err != nil || flags.NArg() != 1 || *keep < 0 {
		return errors.New(usage)
	}
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}
	ctx := context.Background()
	conn, err := openDB(ctx, cfg)
	if err != nil {
		return err
	}
	defer conn.Close()
	dest := flags.Arg(0)
	if *keep > 0 {
		dest, err = app.RotatingBackup(ctx, conn, cfg.DataDir, dest, time.Now(), *keep)
	} else {
		err = app.Backup(ctx, conn, cfg.DataDir, dest)
	}
	if err != nil {
		return err
	}
	fmt.Println("backup written to", dest)
	return nil
}

// revokeTokens deletes every agent token and session; run it after a restore
// or a downgrade, before the server accepts requests again.
func revokeTokens() error {
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}
	ctx := context.Background()
	conn, err := openDB(ctx, cfg)
	if err != nil {
		return err
	}
	defer conn.Close()
	n, err := (&app.App{DB: conn}).RevokeAllAPITokens(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("revoked %d agent tokens and signed everyone out\n", n)
	return nil
}

// verify checks every stored original and report against its recorded
// SHA-256; run it after a restore.
func verify() error {
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}
	ctx := context.Background()
	conn, err := openDB(ctx, cfg)
	if err != nil {
		return err
	}
	defer conn.Close()
	files, err := app.NewFiles(cfg.DataDir)
	if err != nil {
		return err
	}
	r, err := (&app.App{DB: conn, Files: files}).Verify(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("checked %d receipt originals and %d reports\n", r.Receipts, r.Reports)
	for _, p := range r.Problems {
		fmt.Println("PROBLEM:", p)
	}
	if len(r.Problems) > 0 {
		return fmt.Errorf("%d problems found", len(r.Problems))
	}
	fmt.Println("all checksums match")
	return nil
}

func healthcheck() error {
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}
	client := http.Client{Timeout: 3 * time.Second}
	addr := cfg.Listen
	if addr != "" && addr[0] == ':' {
		addr = "127.0.0.1" + addr
	}
	resp, err := client.Get("http://" + addr + "/healthz")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

// newReader builds the configured receipt reader, or nil without one.
func newReader(x ExtractConfig) app.Extractor {
	if !x.Enabled {
		return nil
	}
	switch x.Provider {
	case "gemini":
		return extract.NewGemini(x.APIKey, x.Model, x.BaseURL)
	case "openai":
		reader := extract.NewOpenAI(x.APIKey, x.Model, x.BaseURL)
		reader.Effort = x.Effort
		return reader
	default:
		var opts []option.RequestOption
		if x.BaseURL != "" {
			opts = append(opts, option.WithBaseURL(x.BaseURL))
		}
		return extract.NewClaude(x.APIKey, x.Model, x.Fallback, opts...)
	}
}

// Label names the receipt reader for logs: provider, model (defaults
// resolved) and a custom endpoint, or "off".
func (x ExtractConfig) Label() string {
	if !x.Enabled {
		return "off"
	}
	label := x.Provider + " " + x.Info().Model
	if x.BaseURL != "" {
		label += " via " + folderimport.Redact(x.BaseURL)
	}
	return label
}
