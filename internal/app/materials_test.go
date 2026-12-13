package app_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/prusa3d/prusa-connect/sdk/routesapi"

	"github.com/uf-cpe-design-lab/print-requests/internal/app"
	"github.com/uf-cpe-design-lab/print-requests/internal/form"
	"github.com/uf-cpe-design-lab/print-requests/internal/store"
)

const (
	jetBlack  = "11111111-0000-0000-0000-000000000000"
	petgClear = "22222222-0000-0000-0000-000000000000"
)

// spool is one row as the Materials extension 0.3.1 answers it: no photo
// and no url.
func spool(uuid, brand, name, kind string, grams float64) map[string]any {
	return map[string]any{
		"id": 1, "material_uuid": uuid, "material_name": name, "brand_name": brand, "type": kind,
		"color_rgba": "#1c1c1cff", "remaining_weight_g": grams, "archived_at": nil, "tool": nil,
	}
}

func TestTheCatalogGroupsTheSpoolsInStock(t *testing.T) {
	h := newHarness(t, nil)

	loaded := spool(jetBlack, "Prusament", "PLA Jet Black", "PLA", 300)
	loaded["tool"] = map[string]any{"device": "mk4-1", "index": 0}
	archived := spool(petgClear, "Prusament", "PETG Clear", "PETG", 900)
	archived["archived_at"] = "2026-11-01T00:00:00Z"

	caller := &stockCaller{answer: func(p routesapi.CallParams) (routesapi.Response, error) {
		if p.Module != app.MaterialsModule || p.Method != http.MethodGet {
			t.Errorf("called %s %s %s", p.Module, p.Method, p.Path)
		}

		switch p.Query {
		case "limit=100&offset=0":
			next := 4

			return spools([]map[string]any{
				spool(jetBlack, "Prusament", "PLA Jet Black", "PLA", 800), loaded, archived,
				spool(petgClear, "Prusament", "PETG Clear", "PETG", 0), // empty
			}, &next), nil
		case "limit=100&offset=4":
			return spools([]map[string]any{
				spool("", "", " ", "", 500), // nameless
				spool("33333333-0000-0000-0000-000000000000", "Generic", "TPU", "TPU", 250),
			}, nil), nil
		}

		t.Errorf("asked for %q", p.Query)

		return routesapi.Response{Status: http.StatusNotFound}, nil
	}}
	h.svc.Calls = caller

	catalog := h.svc.Materials(context.Background())
	if !catalog.Ready || catalog.Detail != "" {
		t.Fatalf("the catalog is not ready: %q", catalog.Detail)
	}

	names := []string{}
	for _, choice := range catalog.Choices {
		names = append(names, choice.Name)
	}

	if strings.Join(names, "|") != "*|Generic TPU|Prusament PLA Jet Black" {
		t.Fatalf("the choices are %v", names)
	}

	if anyChoice := catalog.Choices[0]; anyChoice.Label != "No preference" || !anyChoice.InStock {
		t.Errorf("no preference reads %+v", anyChoice)
	}

	black := catalog.Choices[2]
	if black.Spools != 2 || black.Grams != 1100 || black.Loaded != 1 || black.ID != jetBlack || black.Type != "PLA" ||
		black.Color != "#1c1c1cff" || black.Photo || black.URL != "" {
		t.Errorf("the jet black group reads %+v", black)
	}

	// The answer is kept for a minute.
	h.svc.MaterialNames()
	h.svc.AnyLabel()

	if n := caller.count("/spools"); n != 2 {
		t.Errorf("the stock was read %d times, want one read of two pages", n)
	}
}

func TestACatalogThatCarriesPhotosOffersThem(t *testing.T) {
	h := newHarness(t, nil)

	withPhoto := spool(jetBlack, "Prusament", "PLA Jet Black", "PLA", 800)
	withPhoto["photo"], withPhoto["url"] = true, "https://example.com/pla-jet-black"
	noUUID := spool("", "Generic", "PETG", "PETG", 800)
	noUUID["photo"] = true

	h.svc.Calls = &stockCaller{answer: func(routesapi.CallParams) (routesapi.Response, error) {
		return spools([]map[string]any{withPhoto, noUUID}, nil), nil
	}}

	choices := map[string]app.Choice{}
	for _, choice := range h.svc.Materials(context.Background()).Choices {
		choices[choice.Name] = choice
	}

	if c := choices["Prusament PLA Jet Black"]; !c.Photo || c.URL != "https://example.com/pla-jet-black" {
		t.Errorf("the photo is not offered: %+v", c)
	}

	if c := choices["Generic PETG"]; c.Photo {
		t.Errorf("a photo is offered with no material to fetch it by: %+v", c)
	}
}

func TestTheCatalogSaysWhyItIsEmpty(t *testing.T) {
	cases := []struct {
		name   string
		calls  app.Caller
		detail string
	}{
		{"no calls", nil, "call no other module"},
		{"not installed", &stockCaller{answer: func(routesapi.CallParams) (routesapi.Response, error) {
			return routesapi.Response{}, errors.New("routesapi: the module is not available")
		}}, "not installed or not running"},
		{"an error", &stockCaller{answer: func(routesapi.CallParams) (routesapi.Response, error) {
			return routesapi.Response{}, errors.New("timed out")
		}}, "did not answer: timed out"},
		{"a refusal", &stockCaller{answer: func(routesapi.CallParams) (routesapi.Response, error) {
			return routesapi.Response{Status: http.StatusInternalServerError, Body: []byte("boom")}, nil
		}}, "answered 500: boom"},
		{"not JSON", &stockCaller{answer: func(routesapi.CallParams) (routesapi.Response, error) {
			return routesapi.Response{Status: http.StatusOK, Body: []byte("<html>")}, nil
		}}, "GET /spools"},
		{"no spools", &stockCaller{answer: func(routesapi.CallParams) (routesapi.Response, error) {
			return spools(nil, nil), nil
		}}, "holds no spools in stock"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t, nil)
			h.svc.Calls = c.calls

			catalog := h.svc.Materials(context.Background())
			if catalog.Ready || !strings.Contains(catalog.Detail, c.detail) {
				t.Fatalf("got ready %v, %q; want %q", catalog.Ready, catalog.Detail, c.detail)
			}

			// The form still offers no preference, and takes it.
			if len(catalog.Choices) != 1 || catalog.Choices[0].Name != store.AnyMaterial {
				t.Fatalf("the choices are %+v", catalog.Choices)
			}

			if _, err := h.svc.Submit(app.Submission{Name: "Alice Example", Email: "alice@example.edu", Accepted: true,
				All: map[string]any{"material": []any{"*"}}, Files: []app.Upload{h.upload("a.stl", "x")}}); err != nil {
				t.Fatalf("no preference was refused: %v", err)
			}
		})
	}
}

func TestAFormWithoutNoPreferenceOffersOnlyTheStock(t *testing.T) {
	h := newHarness(t, nil)

	spec := h.svc.Form()
	for i := range spec.Fields {
		if spec.Fields[i].ID == form.FieldMaterial {
			spec.Fields[i].Any = ""
		}
	}

	must(h.svc.SetForm(spec))

	if h.svc.AnyLabel() != "" {
		t.Fatalf("no preference is %q", h.svc.AnyLabel())
	}

	for _, name := range h.svc.MaterialNames() {
		if name == store.AnyMaterial {
			t.Fatal("no preference is offered")
		}
	}

	_, err := h.svc.Submit(app.Submission{Name: "Alice Example", Email: "alice@example.edu", Accepted: true,
		All: map[string]any{"material": []any{"*"}}, Files: []app.Upload{h.upload("a.stl", "x")}})
	if !errors.Is(err, app.ErrInvalid) {
		t.Fatalf("no preference answered %v", err)
	}
}

func TestSpoolSyncIsReadWhenMaterialsIsNotThere(t *testing.T) {
	h := newHarness(t, nil)
	h.svc.Calls = &stockCaller{answer: func(p routesapi.CallParams) (routesapi.Response, error) {
		if p.Module != app.SpoolSyncModule {
			return routesapi.Response{}, errors.New("routesapi: the module is not available")
		}

		return spools([]map[string]any{spool(jetBlack, "Prusament", "PLA Jet Black", "PLA", 800)}, nil), nil
	}}

	catalog := h.svc.Materials(context.Background())
	if !catalog.Ready || catalog.Choices[len(catalog.Choices)-1].Name != "Prusament PLA Jet Black" {
		t.Fatalf("got %+v", catalog)
	}
}

// photo is a 1000×500 PNG: clear on the left, red on the right.
func photo(t *testing.T) []byte {
	t.Helper()

	img := image.NewNRGBA(image.Rect(0, 0, 1000, 500))
	for y := range 500 {
		for x := 500; x < 1000; x++ {
			img.Set(x, y, color.NRGBA{R: 255, A: 255})
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

func photoCaller(body []byte, status int) *stockCaller {
	return &stockCaller{answer: func(p routesapi.CallParams) (routesapi.Response, error) {
		if strings.HasSuffix(p.Path, "/photo") {
			return routesapi.Response{Status: status, Body: body}, nil
		}

		return spools(nil, nil), nil
	}}
}

func TestAMaterialPhotoIsShrunkOnWhiteAndKept(t *testing.T) {
	h := newHarness(t, nil)
	caller := photoCaller(photo(t), http.StatusOK)
	h.svc.Calls = caller

	raw := must(h.svc.MaterialImage(context.Background(), jetBlack))

	img, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("the preview is not a JPEG: %v", err)
	}

	if b := img.Bounds(); b.Dx() != 480 || b.Dy() != 240 {
		t.Fatalf("the preview is %v, want 480×240", b)
	}

	if r, g, b, _ := img.At(100, 120).RGBA(); r>>8 < 240 || g>>8 < 240 || b>>8 < 240 {
		t.Errorf("the clear half is not white: %d %d %d", r>>8, g>>8, b>>8)
	}

	if r, g, b, _ := img.At(400, 120).RGBA(); r>>8 < 220 || g>>8 > 40 || b>>8 > 40 {
		t.Errorf("the red half is %d %d %d", r>>8, g>>8, b>>8)
	}

	if _, err := os.Stat(filepath.Join(h.dir, "images", jetBlack+".jpg")); err != nil {
		t.Fatalf("the preview is not kept: %v", err)
	}

	if again := must(h.svc.MaterialImage(context.Background(), jetBlack)); !bytes.Equal(again, raw) {
		t.Fatal("the kept preview differs")
	}

	if n := caller.count("/materials/" + jetBlack + "/photo"); n != 1 {
		t.Fatalf("the photo was fetched %d times", n)
	}
}

func TestASmallPhotoKeepsItsSize(t *testing.T) {
	h := newHarness(t, nil)

	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewGray(image.Rect(0, 0, 40, 30)))
	h.svc.Calls = photoCaller(buf.Bytes(), http.StatusOK)

	img, err := jpeg.Decode(bytes.NewReader(must(h.svc.MaterialImage(context.Background(), petgClear))))
	if err != nil || img.Bounds().Dx() != 40 || img.Bounds().Dy() != 30 {
		t.Fatalf("got %v %v", img.Bounds(), err)
	}
}

func TestAMaterialWithoutAPhotoHasNone(t *testing.T) {
	cases := []struct {
		name  string
		id    string
		calls app.Caller
	}{
		{"a bad id", "../../etc/passwd", photoCaller(nil, http.StatusOK)},
		{"no calls", jetBlack, nil},
		{"no photo", jetBlack, photoCaller(nil, http.StatusNotFound)},
		{"not a picture", jetBlack, photoCaller([]byte("not a picture"), http.StatusOK)},
		{"an error", jetBlack, &stockCaller{answer: func(routesapi.CallParams) (routesapi.Response, error) {
			return routesapi.Response{}, errors.New("not available")
		}}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t, nil)
			h.svc.Calls = c.calls

			if _, err := h.svc.MaterialImage(context.Background(), c.id); !errors.Is(err, app.ErrNotFound) {
				t.Fatalf("got %v", err)
			}

			if kept, _ := filepath.Glob(filepath.Join(h.dir, "images", "*")); len(kept) != 0 {
				t.Fatalf("kept %v", kept)
			}
		})
	}
}

func TestAColourWithNoOpacityIsShownSolid(t *testing.T) {
	for in, want := range map[string]string{
		"#00000000": "#000000ff", // a catalogue's black, written with no opacity
		"#1A2B3C00": "#1A2B3Cff",
		"#00000080": "#00000080", // translucent stays translucent
		"#222f2eff": "#222f2eff",
		"#abc":      "#abc",
		"":          "",
	} {
		if got := app.Opaque(in); got != want {
			t.Errorf("Opaque(%q) = %q, want %q", in, got, want)
		}
	}
}
