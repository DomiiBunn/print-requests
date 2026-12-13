package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// SpoolSync (https://www.spool-sync.com) is a self-hosted filament inventory.
// With spoolsync_url set, the form's materials are those of its spools, read
// from GET /api/v1/spools with an API token that holds spools:view.

const (
	spoolSyncPageSize = 200 // the most SpoolSync answers at once
	spoolSyncPages    = 20
	spoolSyncMaxBody  = 8 << 20
	// spoolSyncCore is the weight of an empty spool when neither the spool nor
	// its filament type says, as SpoolSync assumes it.
	spoolSyncCore = 200
)

// spoolSyncClient follows no redirect: the module connects to the address in
// spoolsync_url and no other, and the token goes nowhere else.
var spoolSyncClient = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// spoolSyncSpool is one spool as SpoolSync answers it. Its weights are gross:
// the filament and the empty spool together.
type spoolSyncSpool struct {
	Current     float64  `json:"currentWeight_g"`
	Core        *float64 `json:"coreWeight_g"`
	Status      string   `json:"status"`
	OrderStatus string   `json:"orderStatus"`
	ArchivedAt  *string  `json:"archivedAt"`
	Filament    struct {
		ID       string   `json:"filamentTypeId"`
		Brand    string   `json:"brand"`
		Name     string   `json:"name"`
		Material string   `json:"material"`
		Color    string   `json:"color"` // the colour's name, such as Black
		Hex      string   `json:"colorHex"`
		Core     *float64 `json:"spoolWeight_g"`
	} `json:"filamentType"`
	Holder *struct {
		Printer *string `json:"attachedPrinterId"`
	} `json:"spoolHolder"`
}

// spoolSyncCatalog reads the stock of the SpoolSync server at base.
func (s *Service) spoolSyncCatalog(ctx context.Context, base, token string) Catalog {
	if token == "" {
		return Catalog{Detail: "spoolsync_url is set without spoolsync_token. Create an API token in SpoolSync with the spools:view permission and put it there."}
	}

	rows, err := readSpoolSync(ctx, base, token)
	if err != nil {
		return Catalog{Detail: "SpoolSync did not answer: " + err.Error()}
	}

	catalog := groupStock(rows)
	if len(catalog.Choices) == 0 {
		return Catalog{Detail: "SpoolSync holds no spools in stock yet. Add your spools there and the form offers them."}
	}

	catalog.Ready = true

	return catalog
}

// readSpoolSync answers the spools SpoolSync holds that have arrived and are
// neither spent nor archived.
func readSpoolSync(ctx context.Context, base, token string) ([]spoolRow, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var rows []spoolRow

	for page := 1; page <= spoolSyncPages; page++ {
		items, total, err := spoolSyncPage(ctx, base, token, page)
		if err != nil {
			return nil, err
		}

		for _, spool := range items {
			// A spool still on order is not on the shelf. SpoolSync leaves
			// spent spools out unless asked for them.
			if spool.OrderStatus == "ORDERED" || spool.Status == "SPENT" {
				continue
			}

			rows = append(rows, spool.row())
		}

		if len(items) == 0 || page*spoolSyncPageSize >= total {
			break
		}
	}

	return rows, nil
}

func spoolSyncPage(ctx context.Context, base, token string, page int) ([]spoolSyncSpool, int, error) {
	address := base + "/api/v1/spools?archived=false&pageSize=" + strconv.Itoa(spoolSyncPageSize) + "&page=" + strconv.Itoa(page)

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("spoolsync_url is not an address: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Accept", "application/json")

	answer, err := spoolSyncClient.Do(request)
	if err != nil {
		return nil, 0, err
	}
	defer answer.Body.Close()

	switch {
	case answer.StatusCode == http.StatusUnauthorized:
		return nil, 0, errors.New("it refused the token. Check spoolsync_token")
	case answer.StatusCode == http.StatusForbidden:
		return nil, 0, errors.New("the token may not list spools. Give it the spools:view permission")
	case answer.StatusCode >= 300 && answer.StatusCode < 400:
		return nil, 0, fmt.Errorf("it redirects to %q. Set spoolsync_url to the address it serves", answer.Header.Get("Location"))
	case answer.StatusCode != http.StatusOK:
		return nil, 0, fmt.Errorf("GET /api/v1/spools answered %d", answer.StatusCode)
	}

	var body struct {
		Items *[]spoolSyncSpool `json:"items"`
		Total int               `json:"total"`
	}
	if err = json.NewDecoder(io.LimitReader(answer.Body, spoolSyncMaxBody)).Decode(&body); err != nil {
		return nil, 0, fmt.Errorf("GET /api/v1/spools: %w", err)
	}

	if body.Items == nil {
		return nil, 0, errors.New("GET /api/v1/spools answered no list of spools. Check spoolsync_url")
	}

	return *body.Items, body.Total, nil
}

// row answers a SpoolSync spool in the shape the stock is grouped from.
func (s spoolSyncSpool) row() spoolRow {
	core := float64(spoolSyncCore)

	switch {
	case s.Core != nil:
		core = *s.Core
	case s.Filament.Core != nil:
		core = *s.Filament.Core
	}

	row := spoolRow{
		MaterialUUID: s.Filament.ID,
		BrandName:    s.Filament.Brand,
		MaterialName: s.materialName(),
		Type:         strings.TrimSpace(s.Filament.Material),
		Color:        rgba(s.Filament.Hex),
		Remaining:    s.Current - core,
		ArchivedAt:   s.ArchivedAt,
	}

	if s.Holder != nil && s.Holder.Printer != nil {
		row.Tool = &struct{}{}
	}

	return row
}

// materialName answers a filament type's name as people pick it. SpoolSync
// keeps the material and the colour's name apart from the type's name, so a
// type named "Basic" reads "PLA Basic Black", and one that already names both,
// such as "PLA Galaxy Black", stays as it is.
func (s spoolSyncSpool) materialName() string {
	name := strings.TrimSpace(s.Filament.Name)

	if material := strings.TrimSpace(s.Filament.Material); material != "" && !mentions(s.Filament.Brand+" "+name, material) {
		name = strings.TrimSpace(material + " " + name)
	}

	if colour := strings.TrimSpace(s.Filament.Color); colour != "" && !mentions(name, colour) {
		name = strings.TrimSpace(name + " " + colour)
	}

	return name
}

// mentions is whether text holds word on its own, not inside a longer word,
// ignoring case.
func mentions(text, word string) bool {
	text, word = strings.ToLower(text), strings.ToLower(word)

	alnum := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

	for from := 0; ; {
		at := strings.Index(text[from:], word)
		if at < 0 {
			return false
		}

		at += from
		before, _ := utf8.DecodeLastRuneInString(text[:at])
		after, _ := utf8.DecodeRuneInString(text[at+len(word):])

		if !alnum(before) && !alnum(after) {
			return true
		}

		from = at + 1
	}
}

// rgba answers a SpoolSync colour, such as #1a2b3c, as #rrggbbaa, or "" when
// it is not a colour.
func rgba(hex string) string {
	digits := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(digits) == 6 {
		digits += "ff"
	}

	if _, err := strconv.ParseUint(digits, 16, 32); err != nil || len(digits) != 8 {
		return ""
	}

	return "#" + strings.ToLower(digits)
}
