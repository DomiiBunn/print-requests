package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/routesapi"

	"github.com/uf-cpe-design-lab/print-requests/internal/form"
	"github.com/uf-cpe-design-lab/print-requests/internal/store"
)

// MaterialsModule is the namespace of Prusa's Materials extension, the one
// place the materials and their stock are kept.
const MaterialsModule = "com.github.aux.prusa3d.materials"

// SpoolSyncModule is SpoolSync's extension, which answers GET /spools as
// Materials does and is read when Materials is not there.
const SpoolSyncModule = "com.github.aux.spool-sync.connect-plugin"

// Caller makes a call to another module's routes.
type Caller interface {
	Call(ctx context.Context, params routesapi.CallParams) (routesapi.Response, error)
}

// Choice is one material the form offers.
type Choice struct {
	Name    string  `json:"name"`            // what a request keeps; store.AnyMaterial for no preference
	Label   string  `json:"label,omitempty"` // what people read when it is not the name
	ID      string  `json:"id,omitempty"`    // the material's uuid in the Materials extension
	Type    string  `json:"type,omitempty"`
	Color   string  `json:"color,omitempty"` // #rrggbbaa
	Spools  int     `json:"spools,omitempty"`
	Grams   float64 `json:"grams,omitempty"`
	Loaded  int     `json:"loaded,omitempty"` // spools on a printer tool now
	InStock bool    `json:"in_stock"`
	Note    string  `json:"note,omitempty"`
	Photo   bool    `json:"photo,omitempty"` // a preview is served by the material's ID
	URL     string  `json:"url,omitempty"`   // the product page
}

// Catalog is what the Materials extension holds, and why it holds nothing.
type Catalog struct {
	Ready   bool     `json:"ready"` // the Materials extension answered with spools in stock
	Detail  string   `json:"detail,omitempty"`
	Choices []Choice `json:"choices"`
}

// stock caches what the Materials extension answered.
type stock struct {
	mu      sync.Mutex
	at      time.Time
	catalog Catalog
}

const stockTTL = time.Minute

func (s *Service) materialsCatalog(ctx context.Context) Catalog {
	if s.Calls == nil {
		return Catalog{Detail: "This server lets the module call no other module, so it cannot read Prusa's Materials extension."}
	}

	s.stock.mu.Lock()
	defer s.stock.mu.Unlock()

	if time.Since(s.stock.at) < stockTTL {
		return s.stock.catalog
	}

	from := "Prusa's Materials extension"
	catalog, err := s.readStock(ctx, MaterialsModule)

	if unavailable(err) {
		if fallback, fallbackErr := s.readStock(ctx, SpoolSyncModule); !unavailable(fallbackErr) {
			from, catalog, err = "The SpoolSync extension", fallback, fallbackErr
		}
	}

	switch {
	case unavailable(err):
		catalog = Catalog{Detail: "Prusa's Materials extension is not installed or not running. Install it from Extensions and add your spools there."}
	case err != nil:
		catalog = Catalog{Detail: from + " did not answer: " + err.Error()}
	case len(catalog.Choices) == 0:
		catalog = Catalog{Detail: from + " holds no spools in stock yet. Add your spools there and the form offers them."}
	default:
		catalog.Ready = true
	}

	s.stock.at = time.Now()
	s.stock.catalog = catalog

	return catalog
}

// unavailable is whether the called module is not installed or not running.
func unavailable(err error) bool {
	return err != nil && strings.Contains(err.Error(), "not available")
}

// spoolRow is one spool as the Materials extension answers it. photo and
// url come from its catalogue when it carries them.
type spoolRow struct {
	MaterialUUID string    `json:"material_uuid"`
	MaterialName string    `json:"material_name"`
	BrandName    string    `json:"brand_name"`
	Type         string    `json:"type"`
	Color        string    `json:"color_rgba"`
	Remaining    float64   `json:"remaining_weight_g"`
	ArchivedAt   *string   `json:"archived_at"`
	Tool         *struct{} `json:"tool"`
	Photo        bool      `json:"photo"`
	URL          string    `json:"url"`
}

func (s *Service) readStock(ctx context.Context, module string) (Catalog, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	groups := map[string]*Choice{}
	offset := 0

	for page := 0; page < 20; page++ {
		answer, err := s.Calls.Call(ctx, routesapi.CallParams{
			Module: module, Method: http.MethodGet, Path: "/spools",
			Query: "limit=100&offset=" + strconv.Itoa(offset),
		})
		if err != nil {
			return Catalog{}, err
		}

		if answer.Status != http.StatusOK {
			return Catalog{}, fmt.Errorf("GET /spools answered %d: %s", answer.Status, clip(string(answer.Body), 200))
		}

		var body struct {
			Spools []spoolRow `json:"spools"`
			Next   *int       `json:"next"`
		}
		if err = json.Unmarshal(answer.Body, &body); err != nil {
			return Catalog{}, fmt.Errorf("GET /spools: %w", err)
		}

		for _, spool := range body.Spools {
			if spool.ArchivedAt != nil || spool.Remaining <= 0 {
				continue
			}

			name := strings.TrimSpace(spool.BrandName + " " + spool.MaterialName)
			if name == "" {
				continue
			}

			group, ok := groups[name]
			if !ok {
				group = &Choice{Name: name, ID: spool.MaterialUUID, Type: spool.Type, Color: opaque(spool.Color), InStock: true,
					Photo: spool.Photo && spool.MaterialUUID != "", URL: spool.URL}
				groups[name] = group
			}

			group.Spools++
			group.Grams += spool.Remaining

			if spool.Tool != nil {
				group.Loaded++
			}
		}

		if body.Next == nil {
			break
		}

		offset = *body.Next
	}

	catalog := Catalog{}
	for _, choice := range groups {
		catalog.Choices = append(catalog.Choices, *choice)
	}

	sort.Slice(catalog.Choices, func(i, j int) bool { return catalog.Choices[i].Name < catalog.Choices[j].Name })

	return catalog, nil
}

// AnyLabel answers what the form calls no preference, or "" when it offers
// none.
func (s *Service) AnyLabel() string {
	if field, ok := s.Form().Field(form.FieldMaterial); ok {
		return field.Any
	}

	return ""
}

// Materials answers the materials the form offers: no preference, when the
// form offers it, then every material with a spool in stock.
func (s *Service) Materials(ctx context.Context) Catalog {
	catalog := s.materialsCatalog(ctx)
	out := Catalog{Ready: catalog.Ready, Detail: catalog.Detail}

	if label := s.AnyLabel(); label != "" {
		out.Choices = append(out.Choices, Choice{Name: store.AnyMaterial, Label: label, InStock: true,
			Note: "Staff choose from what is in stock"})
	}

	out.Choices = append(out.Choices, catalog.Choices...)

	return out
}

// MaterialNames answers every name a request may choose.
func (s *Service) MaterialNames() []string {
	catalog := s.Materials(context.Background())
	names := make([]string, 0, len(catalog.Choices))

	for _, choice := range catalog.Choices {
		names = append(names, choice.Name)
	}

	return names
}

// materialPhoto fetches a material's photo from the Materials extension.
func (s *Service) materialPhoto(ctx context.Context, id string) ([]byte, error) {
	if s.Calls == nil {
		return nil, ErrNotFound
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	answer, err := s.Calls.Call(ctx, routesapi.CallParams{
		Module: MaterialsModule, Method: http.MethodGet, Path: "/materials/" + url.PathEscape(id) + "/photo",
	})
	if err != nil {
		return nil, err
	}

	if answer.Status != http.StatusOK {
		return nil, ErrNotFound
	}

	return answer.Body, nil
}

// opaque answers a colour a swatch can show. A catalogue that writes a
// material's colour with no opacity at all, such as #00000000, means the
// colour, not an invisible material, so the alpha is taken as full. A
// translucent material keeps the alpha it has.
func opaque(rgba string) string {
	if len(rgba) == 9 && strings.HasPrefix(rgba, "#") && strings.EqualFold(rgba[7:], "00") {
		return rgba[:7] + "ff"
	}

	return rgba
}
