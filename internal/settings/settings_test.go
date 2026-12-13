package settings

import (
	"errors"
	"strings"
	"sync"
	"testing"
)

// valid answers settings Read takes, for a case to change.
func valid() Sent {
	return Sent{MaxUploadMiB: 100, MaxFiles: 10, SMTPPort: 587}
}

func TestDefaults(t *testing.T) {
	d := Defaults()

	if d.ServiceName != "Print service" || !d.RequireConfirmation || !d.PickupStep || d.MaxUploadMiB != 100 || d.MaxFiles != 10 || d.SMTPPort != 587 {
		t.Fatalf("defaults %+v", d)
	}

	if d.MailEnabled() || d.Confirming() || d.CamerasEnabled() || !d.DomainAllowed("anyone@example.com") {
		t.Fatal("the defaults turn on mail or cameras, or close the domains")
	}

	// The defaults pass their own check.
	if _, err := Read(d.Sent); err != nil {
		t.Fatalf("the defaults are refused: %v", err)
	}
}

func TestReadRefuses(t *testing.T) {
	cases := map[string]func(*Sent){
		"no upload size":       func(s *Sent) { s.MaxUploadMiB = 0 },
		"too large uploads":    func(s *Sent) { s.MaxUploadMiB = 2049 },
		"no files":             func(s *Sent) { s.MaxFiles = 0 },
		"too many files":       func(s *Sent) { s.MaxFiles = 51 },
		"port 0 with a server": func(s *Sent) { s.SMTPHost, s.SMTPFrom, s.SMTPPort = "mail.example.com", "a@example.com", 0 },
		"port above 65535":     func(s *Sent) { s.SMTPHost, s.SMTPFrom, s.SMTPPort = "mail.example.com", "a@example.com", 65536 },
		"a server and no from": func(s *Sent) { s.SMTPHost = "mail.example.com" },
	}

	for name, change := range cases {
		sent := valid()
		change(&sent)

		if _, err := Read(sent); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestReadTakesTheBounds(t *testing.T) {
	cases := map[string]func(*Sent){
		"smallest":                func(s *Sent) { s.MaxUploadMiB, s.MaxFiles = 1, 1 },
		"largest":                 func(s *Sent) { s.MaxUploadMiB, s.MaxFiles = 2048, 50 },
		"port 0 without a server": func(s *Sent) { s.SMTPPort = 0 },
		"port 465":                func(s *Sent) { s.SMTPHost, s.SMTPFrom, s.SMTPPort = "mail.example.com", "a@example.com", 465 },
	}

	for name, change := range cases {
		sent := valid()
		change(&sent)

		if _, err := Read(sent); err != nil {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestReadCleans(t *testing.T) {
	sent := valid()
	sent.AllowedDomains = []string{" @Example.EDU ", "", "  ", "dept.example.com"}
	sent.PortalURL = " https://print.example.edu/// "
	sent.CoreURL = "http://core.example.edu:8080/"
	sent.EstimateStorage = "  slicing  "

	values, err := Read(sent)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Join(values.AllowedDomains, ",") != "example.edu,dept.example.com" {
		t.Errorf("domains %q", values.AllowedDomains)
	}

	if values.PortalURL != "https://print.example.edu" || values.CoreURL != "http://core.example.edu:8080" || values.EstimateStorage != "slicing" {
		t.Errorf("portal %q core %q storage %q", values.PortalURL, values.CoreURL, values.EstimateStorage)
	}

	if values.ServiceName != "Print service" {
		t.Errorf("an empty service name became %q", values.ServiceName)
	}

	bare, _ := Read(valid())
	if bare.CoreURL != "http://127.0.0.1:8080" || bare.AllowedDomains == nil || len(bare.AllowedDomains) != 0 {
		t.Errorf("core %q domains %#v", bare.CoreURL, bare.AllowedDomains)
	}

	named := valid()
	named.ServiceName = "Maker Space"

	if values, _ = Read(named); values.ServiceName != "Maker Space" {
		t.Errorf("a service name became %q", values.ServiceName)
	}
}

func TestSwitches(t *testing.T) {
	cases := []struct {
		name                      string
		sent                      Sent
		mail, confirming, cameras bool
	}{
		{"nothing", Sent{}, false, false, false},
		{"confirmation without mail", Sent{RequireConfirmation: true}, false, false, false},
		{"mail without confirmation", Sent{SMTPHost: "mail.example.com"}, true, false, false},
		{"mail and confirmation, no portal_url", Sent{SMTPHost: "mail.example.com", RequireConfirmation: true}, true, false, false},
		{"mail, confirmation and portal_url", Sent{SMTPHost: "mail.example.com", RequireConfirmation: true, PortalURL: "https://print.example.edu"}, true, true, false},
		{"a camera token", Sent{CameraToken: "token"}, false, false, true},
	}

	for _, c := range cases {
		v := Values{Sent: c.sent}
		if v.MailEnabled() != c.mail || v.Confirming() != c.confirming || v.CamerasEnabled() != c.cameras {
			t.Errorf("%s: mail %v confirming %v cameras %v", c.name, v.MailEnabled(), v.Confirming(), v.CamerasEnabled())
		}
	}
}

func TestDomainAllowed(t *testing.T) {
	v := Values{Sent: Sent{AllowedDomains: []string{"example.edu", "partner.example.com"}}}

	cases := map[string]bool{
		"alice@example.edu":              true,
		"Alice@EXAMPLE.EDU":              true,
		"bob@cise.example.edu":           true,
		"bob@a.b.example.edu":            true,
		"carol@partner.example.com":      true,
		"carol@example.com":              false,
		"mallory@badexample.edu":         false,
		"mallory@example.edu.evil.com":   false,
		"mallory@example.edu@evil.com":   false,
		"weird@x@example.edu":            true,
		"no-at-sign.example.edu":         false,
		"":                               false,
		"mallory@notpartner.example.com": false,
	}

	for email, want := range cases {
		if got := v.DomainAllowed(email); got != want {
			t.Errorf("%q: allowed %v, want %v", email, got, want)
		}
	}
}

func TestLive(t *testing.T) {
	var live Live

	if live.Ready() || live.Get().ServiceName != "Print service" {
		t.Fatal("an unset Live is not the defaults")
	}

	values, _ := Read(Sent{ServiceName: "Maker Space", MaxUploadMiB: 5, MaxFiles: 2})
	live.Set(values)

	if !live.Ready() || live.Get().ServiceName != "Maker Space" || live.Get().MaxFiles != 2 {
		t.Fatalf("after Set: %+v", live.Get())
	}

	var wg sync.WaitGroup

	for i := range 50 {
		wg.Add(2)

		go func() {
			defer wg.Done()

			v := values
			v.MaxFiles = 1 + i%50
			live.Set(v)
		}()

		go func() {
			defer wg.Done()

			if got := live.Get(); got.MaxFiles < 1 || got.ServiceName != "Maker Space" {
				t.Errorf("a reader saw %+v", got)
			}
		}()
	}

	wg.Wait()
}

func TestSpoolSyncIsOnWithItsAddress(t *testing.T) {
	sent := valid()

	off, err := Read(sent)
	if err != nil || off.SpoolSyncEnabled() {
		t.Fatalf("got %v %v", off.SpoolSyncEnabled(), err)
	}

	sent.SpoolSyncURL, sent.SpoolSyncToken = " https://spools.example.com/ ", " ss_token\n"

	on, err := Read(sent)
	if err != nil {
		t.Fatal(err)
	}

	if !on.SpoolSyncEnabled() || on.SpoolSyncURL != "https://spools.example.com" || on.SpoolSyncToken != "ss_token" {
		t.Errorf("got %q %q", on.SpoolSyncURL, on.SpoolSyncToken)
	}
}
