package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Dschonas04/baukasten/sso"
)

// Nur Verwalter und wer das Kennwort kennt, stellen Anmeldung und Konten um.
func TestNurVerwalterAendernDieAnmeldung(t *testing.T) {
	datei := filepath.Join(t.TempDir(), "sso.json")
	if err := os.WriteFile(datei, []byte(`{"aktiv":true,"aussteller":"https://idp.example","clientId":"foodr","verwalter":"chefin"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &Dienst{kennwort: "geheim", sso: sso.NeuesSSO("Foodr", datei, "FOODR_TEST_AUS")}
	keks := func(sub string) *http.Cookie {
		w := httptest.NewRecorder()
		d.sso.Setzen(w, httptest.NewRequest("GET", "/", nil), sso.Keks, sso.Sitzung{
			SSONutzer: sso.SSONutzer{Kennung: sub, Name: sub}, Aussteller: "https://idp.example",
			ClientID: "foodr", Bis: time.Now().Add(time.Hour).Unix()}, time.Hour)
		return w.Result().Cookies()[0]
	}
	h := d.nurVerwalter(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	frage := func(mach func(*http.Request)) int {
		r := httptest.NewRequest("PUT", "/api/sso/einstellungen", strings.NewReader("{}"))
		mach(r)
		w := httptest.NewRecorder()
		h(w, r)
		return w.Code
	}
	for name, f := range map[string]struct {
		mach func(*http.Request)
		soll int
	}{
		"ohne Anmeldung":  {func(r *http.Request) {}, 403},
		"SSO-Nutzer":      {func(r *http.Request) { r.AddCookie(keks("gast")) }, 403},
		"Verwalter":       {func(r *http.Request) { r.AddCookie(keks("chefin")) }, 204},
		"Kennwort":        {func(r *http.Request) { r.Header.Set("X-Foodr", "geheim") }, 204},
		"Kennwort falsch": {func(r *http.Request) { r.Header.Set("X-Foodr", "falsch") }, 403},
	} {
		if ist := frage(f.mach); ist != f.soll {
			t.Errorf("%s: %d statt %d", name, ist, f.soll)
		}
	}
	// Die Wege des Pakets laufen wirklich über diese Regel.
	web := d.Wege(http.NotFoundHandler())
	for _, weg := range []string{"GET /sso/konten", "POST /sso/konten/totp", "POST /sso/konten/loeschen", "PUT /api/sso/einstellungen"} {
		m, pfad, _ := strings.Cut(weg, " ")
		r := httptest.NewRequest(m, pfad, strings.NewReader("{}"))
		r.AddCookie(keks("gast"))
		w := httptest.NewRecorder()
		web.ServeHTTP(w, r)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s als SSO-Nutzer: %d statt 403", weg, w.Code)
		}
	}
	// Ohne Kennwort und ohne SSO nur mit dem Einrichtungscode.
	offen := &Dienst{sso: sso.NeuesSSO("Foodr", filepath.Join(t.TempDir(), "leer.json"), "FOODR_TEST_AUS")}
	w := httptest.NewRecorder()
	offen.nurVerwalter(func(w http.ResponseWriter, r *http.Request) {})(w, httptest.NewRequest("GET", "/sso/konten", nil))
	if w.Code != http.StatusForbidden {
		t.Errorf("Einrichtung ohne Code: %d statt 403", w.Code)
	}
	// Mit dem Notaus ist die App offen, umstellen darf trotzdem niemand.
	t.Setenv("FOODR_TEST_AUS", "1")
	aus := &Dienst{sso: sso.NeuesSSO("Foodr", datei, "FOODR_TEST_AUS")}
	w = httptest.NewRecorder()
	aus.nurVerwalter(func(w http.ResponseWriter, r *http.Request) {})(w, httptest.NewRequest("PUT", "/api/sso/einstellungen", nil))
	if w.Code != http.StatusForbidden {
		t.Errorf("Notaus: %d statt 403", w.Code)
	}
}
