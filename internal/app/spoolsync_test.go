package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prusa3d/prusa-connect/sdk/routesapi"

	"github.com/uf-cpe-design-lab/print-requests/internal/app"
	"github.com/uf-cpe-design-lab/print-requests/internal/settings"
	"github.com/uf-cpe-design-lab/print-requests/internal/store"
)

const (
	spoolSyncToken = "ss_test-token"
	plaType        = "44444444-0000-0000-0000-000000000000"
)

// syncSpool is one spool as SpoolSync's GET /api/v1/spools answers it: a
// 1000 g spool of black PLA Basic on a 200 g core, weighed gross.
func syncSpool(gross float64, over map[string]any) map[string]any {
	row := map[string]any{
		"spoolId": "1", "currentWeight_g": gross, "coreWeight_g": nil, "status": "ACTIVE",
		"orderStatus": "IN_STOCK", "archivedAt": nil, "spoolHolder": nil,
		"filamentType": map[string]any{
			"filamentTypeId": plaType, "brand": "Example", "name": "Basic", "material": "PLA",
			"color": "Black", "colorHex": "#101010", "spoolWeight_g": 250,
		},
	}
	for key, value := range over {
		row[key] = value
	}

	return row
}

func syncType(brand, name, material, color, hex string) map[string]any {
	return map[string]any{"filamentType": map[string]any{
		"filamentTypeId": brand + name, "brand": brand, "name": name, "material": material,
		"color": color, "colorHex": hex, "spoolWeight_g": 250,
	}}
}

// useSpoolSync points the harness at a SpoolSync that handler plays.
func useSpoolSync(t *testing.T, h *harness, token string, handler http.HandlerFunc) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	before := h.svc.Settings
	h.svc.Settings = func() settings.Values {
		values := before()
		values.SpoolSyncURL, values.SpoolSyncToken = server.URL, token

		return values
	}

	return server
}

func syncPage(w http.ResponseWriter, total int, items ...map[string]any) {
	if items == nil {
		items = []map[string]any{}
	}

	_ = json.NewEncoder(w).Encode(map[string]any{"items": items, "total": total})
}

func TestSpoolSyncOffersItsSpoolsInStock(t *testing.T) {
	h := newHarness(t, nil)
	h.svc.Calls = &stockCaller{answer: func(routesapi.CallParams) (routesapi.Response, error) {
		t.Error("the Materials extension was asked")

		return routesapi.Response{}, errors.New("not available")
	}}

	pages := []string{}

	useSpoolSync(t, h, spoolSyncToken, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/spools" || r.Header.Get("Authorization") != "Bearer "+spoolSyncToken {
			t.Errorf("%s %s with %q", r.Method, r.URL, r.Header.Get("Authorization"))
		}

		if q := r.URL.Query(); q.Get("archived") != "false" || q.Get("pageSize") != "200" {
			t.Errorf("asked %s", r.URL.RawQuery)
		}

		pages = append(pages, r.URL.Query().Get("page"))

		if r.URL.Query().Get("page") == "1" {
			syncPage(w, 201,
				// 1050 gross on the type's 250 g core leaves 800 g.
				syncSpool(1050, nil),
				// Its own core weight wins: 450 - 150 = 300 g, on a printer.
				syncSpool(450, map[string]any{"coreWeight_g": 150, "spoolHolder": map[string]any{"attachedPrinterId": "p1"}}),
				syncSpool(900, map[string]any{"orderStatus": "ORDERED"}),
				syncSpool(900, map[string]any{"status": "SPENT"}),
				syncSpool(900, map[string]any{"archivedAt": "2026-11-01T00:00:00.000Z"}),
				syncSpool(250, nil), // only the core is left
			)

			return
		}

		syncPage(w, 201,
			// In a holder on no printer; to be reordered but still here.
			syncSpool(750, map[string]any{"orderStatus": "REORDER_NEEDED", "spoolHolder": map[string]any{"attachedPrinterId": nil}}),
			syncSpool(1000, syncType("Prusament", "PETG Jet Black", "PETG", "Jet Black", "#24292A")),
		)
	})

	catalog := h.svc.Materials(context.Background())
	if !catalog.Ready || catalog.Detail != "" {
		t.Fatalf("the catalog is not ready: %q", catalog.Detail)
	}

	names := []string{}
	for _, choice := range catalog.Choices {
		names = append(names, choice.Name)
	}

	if strings.Join(names, "|") != "*|Example PLA Basic Black|Prusament PETG Jet Black" {
		t.Fatalf("the choices are %v", names)
	}

	pla := catalog.Choices[1]
	if pla.Spools != 3 || pla.Grams != 1600 || pla.Loaded != 1 || pla.ID != plaType || pla.Type != "PLA" ||
		pla.Color != "#101010ff" || pla.Photo || pla.URL != "" {
		t.Errorf("the PLA group reads %+v", pla)
	}

	// The answer is kept for a minute.
	h.svc.MaterialNames()

	if strings.Join(pages, ",") != "1,2" {
		t.Errorf("the pages read are %v", pages)
	}

	// SpoolSync keeps no photos.
	if _, err := h.svc.MaterialImage(context.Background(), plaType); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("a photo answered %v", err)
	}
}

func TestSpoolSyncNamesAMaterialOnce(t *testing.T) {
	cases := []struct{ brand, name, material, color, hex, want, swatch string }{
		{"Example", "Basic", "PLA", "Black", "#000000", "Example PLA Basic Black", "#000000ff"},
		{"Example", "PLA Galaxy Black", "PLA", "", "#26262E80", "Example PLA Galaxy Black", "#26262e80"},
		{"Example", "Silk PLA+", "PLA", "", "26262e", "Example Silk PLA+", "#26262eff"},
		// PA is not said by "Space", nor Red by "Fired".
		{"Example", "Space", "PA", "", "black", "Example PA Space", ""},
		{"Example", "Fired Clay", "PLA", "Red", "", "Example PLA Fired Clay Red", ""},
		{"Example PETG", "Basic", "PETG", "", "#12", "Example PETG Basic", ""},
	}

	for _, c := range cases {
		t.Run(c.want, func(t *testing.T) {
			h := newHarness(t, nil)
			useSpoolSync(t, h, spoolSyncToken, func(w http.ResponseWriter, _ *http.Request) {
				syncPage(w, 1, syncSpool(1000, syncType(c.brand, c.name, c.material, c.color, c.hex)))
			})

			choices := h.svc.Materials(context.Background()).Choices
			if len(choices) != 2 || choices[1].Name != c.want || choices[1].Color != c.swatch {
				t.Fatalf("the choices are %+v", choices)
			}
		})
	}
}

func TestSpoolSyncSaysWhyItIsEmpty(t *testing.T) {
	answers := func(status int, body string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, body)
		}
	}

	cases := []struct {
		name    string
		token   string
		handler http.HandlerFunc
		detail  string
	}{
		{"no token", "", answers(http.StatusOK, ""), "without spoolsync_token"},
		{"a bad token", spoolSyncToken, answers(http.StatusUnauthorized, ""), "refused the token"},
		{"too few permissions", spoolSyncToken, answers(http.StatusForbidden, ""), "spools:view"},
		{"a redirect", spoolSyncToken, http.RedirectHandler("https://elsewhere.example.com/", http.StatusFound).ServeHTTP, "redirects to"},
		{"an error", spoolSyncToken, answers(http.StatusInternalServerError, "boom"), "answered 500"},
		{"not JSON", spoolSyncToken, answers(http.StatusOK, "<html>"), "did not answer: GET /api/v1/spools"},
		{"not SpoolSync", spoolSyncToken, answers(http.StatusOK, "{}"), "no list of spools"},
		{"no spools", spoolSyncToken, answers(http.StatusOK, `{"items":[],"total":0}`), "holds no spools in stock"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t, nil)
			useSpoolSync(t, h, c.token, c.handler)

			catalog := h.svc.Materials(context.Background())
			if catalog.Ready || !strings.Contains(catalog.Detail, c.detail) {
				t.Fatalf("got ready %v, %q; want %q", catalog.Ready, catalog.Detail, c.detail)
			}

			if len(catalog.Choices) != 1 || catalog.Choices[0].Name != store.AnyMaterial {
				t.Fatalf("the choices are %+v", catalog.Choices)
			}
		})
	}
}

func TestSpoolSyncThatIsGoneSaysSo(t *testing.T) {
	h := newHarness(t, nil)
	useSpoolSync(t, h, spoolSyncToken, func(http.ResponseWriter, *http.Request) {}).Close()

	if catalog := h.svc.Materials(context.Background()); catalog.Ready || !strings.HasPrefix(catalog.Detail, "SpoolSync did not answer: ") {
		t.Fatalf("got %+v", catalog)
	}
}

func TestChangingTheSourceReadsItAtOnce(t *testing.T) {
	h := newHarness(t, nil)
	first := h.svc.Materials(context.Background()) // the Materials extension

	useSpoolSync(t, h, spoolSyncToken, func(w http.ResponseWriter, _ *http.Request) {
		syncPage(w, 1, syncSpool(1000, nil))
	})

	second := h.svc.Materials(context.Background())
	if fmt.Sprint(first.Choices) == fmt.Sprint(second.Choices) || second.Choices[len(second.Choices)-1].Name != "Example PLA Basic Black" {
		t.Fatalf("still %+v", second.Choices)
	}
}
