// Package settings reads the options the operator set for the module and keeps
// the current values for every part of the module that needs them.
package settings

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

// Sent is what the host sends on plugin.configure: every option of
// module.yaml with the operator's value or its default.
type Sent struct {
	ServiceName         string   `json:"service_name"`
	PortalURL           string   `json:"portal_url"`
	AllowedDomains      []string `json:"allowed_domains"`
	RequireConfirmation bool     `json:"require_confirmation"`
	PickupStep          bool     `json:"pickup_step"`
	MaxUploadMiB        int      `json:"max_upload_mib"`
	MaxFiles            int      `json:"max_files"`
	Contact             string   `json:"contact"`
	StaffEmails         []string `json:"staff_emails"`
	SMTPHost            string   `json:"smtp_host"`
	SMTPPort            int      `json:"smtp_port"`
	SMTPUsername        string   `json:"smtp_username"`
	SMTPPassword        string   `json:"smtp_password"`
	SMTPFrom            string   `json:"smtp_from"`
	CameraToken         string   `json:"camera_token"`
	CoreURL             string   `json:"core_url"`
	EstimateStorage     string   `json:"estimate_storage"`
	SpoolSyncURL        string   `json:"spoolsync_url"`
	SpoolSyncToken      string   `json:"spoolsync_token"`
}

// Values is Sent after it was checked and cleaned.
type Values struct {
	Sent
}

// ErrInvalid reports a value the module cannot work with.
var ErrInvalid = errors.New("settings: the value is not accepted")

// Defaults are the values before the host configured the module.
func Defaults() Values {
	return Values{Sent: Sent{
		ServiceName:         "Print service",
		AllowedDomains:      nil,
		RequireConfirmation: true,
		PickupStep:          true,
		MaxUploadMiB:        100,
		MaxFiles:            10,
		SMTPPort:            587,
	}}
}

// Read checks what the host sent.
func Read(sent Sent) (Values, error) {
	switch {
	case sent.MaxUploadMiB < 1 || sent.MaxUploadMiB > 2048:
		return Values{}, fmt.Errorf("%w: max_upload_mib is %d and it is from 1 to 2048", ErrInvalid, sent.MaxUploadMiB)
	case sent.MaxFiles < 1 || sent.MaxFiles > 50:
		return Values{}, fmt.Errorf("%w: max_files is %d and it is from 1 to 50", ErrInvalid, sent.MaxFiles)
	case sent.SMTPHost != "" && (sent.SMTPPort < 1 || sent.SMTPPort > 65535):
		return Values{}, fmt.Errorf("%w: smtp_port is %d", ErrInvalid, sent.SMTPPort)
	case sent.SMTPHost != "" && sent.SMTPFrom == "":
		return Values{}, fmt.Errorf("%w: smtp_from is needed when smtp_host is set", ErrInvalid)
	}

	domains := make([]string, 0, len(sent.AllowedDomains))
	for _, domain := range sent.AllowedDomains {
		domain = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(domain), "@")))
		if domain != "" {
			domains = append(domains, domain)
		}
	}

	sent.AllowedDomains = domains
	sent.PortalURL = strings.TrimRight(strings.TrimSpace(sent.PortalURL), "/")
	sent.CoreURL = strings.TrimRight(strings.TrimSpace(sent.CoreURL), "/")
	sent.EstimateStorage = strings.TrimSpace(sent.EstimateStorage)

	sent.SpoolSyncURL = strings.TrimRight(strings.TrimSpace(sent.SpoolSyncURL), "/")
	sent.SpoolSyncToken = strings.TrimSpace(sent.SpoolSyncToken)

	if sent.CoreURL == "" {
		sent.CoreURL = "http://127.0.0.1:8080"
	}

	if sent.ServiceName == "" {
		sent.ServiceName = "Print service"
	}

	return Values{Sent: sent}, nil
}

// MailEnabled is whether the module sends e-mail.
func (v Values) MailEnabled() bool { return v.SMTPHost != "" }

// LinkMail is whether the module may e-mail links: it has a mail server and
// the portal address to put in them. Without both there is no e-mail sign-in
// and no mailed tracking link; the requester keeps the link shown on the page.
func (v Values) LinkMail() bool { return v.MailEnabled() && v.PortalURL != "" }

// Confirming is whether a new request waits for its requester to open the
// e-mailed link before staff see it.
func (v Values) Confirming() bool { return v.RequireConfirmation && v.LinkMail() }

// CamerasEnabled is whether the portal shows camera snapshots.
func (v Values) CamerasEnabled() bool { return v.CameraToken != "" }

// SpoolSyncEnabled is whether the form's materials come from a SpoolSync
// server rather than Prusa's Materials extension.
func (v Values) SpoolSyncEnabled() bool { return v.SpoolSyncURL != "" }

// DomainAllowed says whether an e-mail address may submit and sign in.
func (v Values) DomainAllowed(email string) bool {
	if len(v.AllowedDomains) == 0 {
		return true
	}

	at := strings.LastIndexByte(email, '@')
	if at < 0 {
		return false
	}

	host := strings.ToLower(email[at+1:])
	for _, domain := range v.AllowedDomains {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}

	return false
}

// Live holds the current values for readers on other goroutines.
type Live struct {
	mu     sync.RWMutex
	values Values
	ready  bool
}

// Set replaces the values.
func (l *Live) Set(values Values) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.values, l.ready = values, true
}

// Get answers the current values, or the defaults before the first Set.
func (l *Live) Get() Values {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if !l.ready {
		return Defaults()
	}

	return l.values
}

// Ready is whether the host configured the module.
func (l *Live) Ready() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return l.ready
}
