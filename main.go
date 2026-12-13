// Command print-requests is a Prusa Connect module: a public portal where
// people ask for prints, a review board for staff, and beds that staff start
// by hand from the Beds tab.
//
// Built on Prusa Connect by Prusa Research.
package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/busapi"
	"github.com/prusa3d/prusa-connect/sdk/deviceapi"
	"github.com/prusa3d/prusa-connect/sdk/extension"
	"github.com/prusa3d/prusa-connect/sdk/routesapi"
	"github.com/prusa3d/prusa-connect/sdk/storageapi"
	"github.com/prusa3d/prusa-connect/sdk/wire"
	"github.com/prusa3d/prusa-connect/sdk/wirerpc"

	"github.com/uf-cpe-design-lab/print-requests/internal/app"
	"github.com/uf-cpe-design-lab/print-requests/internal/estimate"
	"github.com/uf-cpe-design-lab/print-requests/internal/follow"
	"github.com/uf-cpe-design-lab/print-requests/internal/mail"
	"github.com/uf-cpe-design-lab/print-requests/internal/portal"
	"github.com/uf-cpe-design-lab/print-requests/internal/settings"
	"github.com/uf-cpe-design-lab/print-requests/internal/staff"
	"github.com/uf-cpe-design-lab/print-requests/internal/store"
)

const (
	name    = "print-requests"
	release = extension.Version("0.1.3")
)

//go:embed openapi.json
var openAPI []byte

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
		os.Exit(1)
	}
}

func logf(format string, args ...any) { fmt.Fprintf(os.Stderr, format, args...) }

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	line, err := wire.Handshake{
		Protocol: wire.ProtocolMajor,
		MinMinor: wire.MinMinor,
		MaxMinor: wire.MaxMinor,
		Address:  wire.StdioAddress,
	}.Line()
	if err != nil {
		return fmt.Errorf("render the handshake: %w", err)
	}

	if _, err = os.Stdout.WriteString(line); err != nil {
		return fmt.Errorf("write the handshake: %w", err)
	}

	serves := wirerpc.Methods{}

	conn, err := wirerpc.NewConn(stdio{}, wirerpc.Options{Role: wirerpc.RoleChild, Methods: serves})
	if err != nil {
		return fmt.Errorf("build the session: %w", err)
	}

	m := &module{ctx: ctx, conn: conn, live: &settings.Live{}}
	m.mailer = mail.New(ctx, m.live.Get, logf)

	serves[wirerpc.MethodInfo] = func(context.Context, wirerpc.Call) (any, error) {
		return routesapi.Describe(wirerpc.Info{
			Name: name, Version: release, Contract: wirerpc.Contract,
			Serves: []wirerpc.Method{wirerpc.MethodConfigure},
		}, openAPI)
	}
	serves[wirerpc.MethodShutdown] = func(context.Context, wirerpc.Call) (any, error) {
		logf("%s was asked to stop\n", name)
		stop()

		return nil, nil
	}
	serves[wirerpc.MethodConfigure] = wirerpc.ConfigureGranted(m.configure)
	serves[routesapi.MethodServe] = routesapi.Serve(http.HandlerFunc(m.serveStaff))

	logf("%s %s is serving on stdio as pid %d\n", name, release, os.Getpid())

	if err = conn.Serve(ctx); err != nil {
		return fmt.Errorf("serve: %w", err)
	}

	return nil
}

type module struct {
	ctx    context.Context
	conn   *wirerpc.Conn
	live   *settings.Live
	mailer *mail.Mailer

	mu        sync.Mutex
	svc       *app.Service
	staff     atomic.Pointer[http.Handler]
	port      int
	portalErr string
	mailErr   atomic.Pointer[string]
}

func (m *module) configure(_ context.Context, sent settings.Sent, grants wirerpc.Grants) error {
	values, err := settings.Read(sent)
	if err != nil {
		return err //nolint:wrapcheck // the operator reads it as written.
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.live.Set(values)

	if values.MailEnabled() {
		go m.checkMail(values)
	}

	if m.svc != nil {
		return nil // a later configure changes the settings only
	}

	if grants.Data == "" {
		return errors.New("the operator granted this module no data directory. Approve its needs.data request")
	}

	st, err := store.Open(grants.Data, time.Now)
	if err != nil {
		return err //nolint:wrapcheck // names the file.
	}

	fleet := deviceapi.NewClient(m.conn)
	calls := routesapi.NewClient(m.conn)
	svc := &app.Service{
		Store: st, Mail: m.mailer, Settings: m.live.Get, Fleet: fleet,
		Calls: calls, Log: logf,
	}

	app.ProfileCheck = profileSummary
	svc.WriteProject = writeProject

	if values.EstimateStorage != "" {
		svc.Estimator = estimator{slicer: estimate.New(estimate.Options{
			Calls: calls, Files: storageapi.NewClient(m.conn), Storage: values.EstimateStorage,
			Profile: svc.SlicerProfile, Application: name + " " + string(release),
		})}
	}

	if listen, ok := grants.Listen["portal"]; ok && listen.Port > 0 {
		m.port = listen.Port

		server := portal.New(svc)

		go func() {
			if err := server.Serve(m.ctx, listen.Port, logf); err != nil {
				logf("%s: %v\n", name, err)

				m.mu.Lock()
				m.portalErr = err.Error()
				m.mu.Unlock()
			}
		}()
	} else {
		m.portalErr = "the operator granted no port for the portal. Approve the install with -approve-listen"
		logf("%s: %s\n", name, m.portalErr)
	}

	svc.RereadGcode()

	handler := staff.New(svc, m.status)
	m.staff.Store(&handler)
	m.svc = svc

	go follow.Run(m.ctx, busFeed{conn: m.conn}, fleet, svc, logf)

	logf("%s keeps its records in %s\n", name, grants.Data)

	return nil
}

func (m *module) checkMail(values settings.Values) {
	if err := mail.Check(values); err != nil {
		text := err.Error()
		m.mailErr.Store(&text)
		logf("%s: the mail server check failed: %v\n", name, err)

		return
	}

	m.mailErr.Store(nil)
}

func (m *module) status() map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()

	values := m.live.Get()
	mailError := ""

	if text := m.mailErr.Load(); text != nil {
		mailError = *text
	}

	catalog := m.svc.Materials(m.ctx)
	estimates, why := m.svc.EstimatesReady(m.ctx)

	source := "materials"
	if values.SpoolSyncEnabled() {
		source = "spoolsync"
	}

	return map[string]any{
		"version":          string(release),
		"portal_port":      m.port,
		"portal_url":       values.PortalURL,
		"portal_error":     m.portalErr,
		"mail":             values.MailEnabled(),
		"sign_in":          values.LinkMail(),
		"mail_error":       mailError,
		"confirming":       values.Confirming(),
		"allowed_domains":  values.AllowedDomains,
		"cameras":          values.CamerasEnabled(),
		"materials":        catalog.Ready,
		"materials_note":   catalog.Detail,
		"materials_source": source,
		"estimates":        estimates,
		"estimates_note":   why,
		"profile":          m.svc.Profile(),
	}
}

func (m *module) serveStaff(w http.ResponseWriter, r *http.Request) {
	handler := m.staff.Load()
	if handler == nil {
		w.Header().Set("Content-Type", "application/problem+json")
		w.Header().Set("Retry-After", "2")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"title":"Service Unavailable","status":503,"code":"print-requests/STARTING","detail":"the module is starting"}`))

		return
	}

	(*handler).ServeHTTP(w, r)
}

type busFeed struct {
	conn *wirerpc.Conn
}

func (f busFeed) Subscribe(ctx context.Context, params busapi.SubscribeParams, onWindow func(busapi.Window) error) error {
	return busapi.Subscribe(ctx, f.conn, params, onWindow) //nolint:wrapcheck // busapi names the method.
}

type stdio struct{}

func (stdio) Read(p []byte) (int, error)  { return os.Stdin.Read(p) }
func (stdio) Write(p []byte) (int, error) { return os.Stdout.Write(p) }
func (stdio) Close() error                { return os.Stdin.Close() }
