package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Anbindung an den eigenen Sprachmodell-Server im Heimnetz (llama-server oder
// jeder andere Server mit OpenAI-Schnittstelle /v1). Nichts verlaesst das Netz.

type KI struct {
	Adresse string // z. B. http://localhost:8080 (ohne /v1)
	Modell  string
	Klient  *http.Client
}

func NeueKI(adresse, modell string, zeit time.Duration) *KI {
	return &KI{
		Adresse: strings.TrimRight(adresse, "/"),
		Modell:  modell,
		Klient:  &http.Client{Timeout: zeit},
	}
}

type nachricht struct {
	Rolle  string `json:"role"`
	Inhalt string `json:"content"`
}

type chatAnfrage struct {
	Modell      string         `json:"model"`
	Nachrichten []nachricht    `json:"messages"`
	Strom       bool           `json:"stream"`
	Temperatur  float64        `json:"temperature"`
	Format      map[string]any `json:"response_format,omitempty"`
	// Denkende Modelle (gemma4, qwen3) schreiben sonst erst seitenweise
	// Gedanken: das dauert das Zehnfache und sprengt bei JSON das
	// Kontextfenster, die eigentliche Antwort bleibt dann leer.
	Vorlage map[string]any `json:"chat_template_kwargs,omitempty"`
}

var nichtDenken = map[string]any{"enable_thinking": false}

type chatAntwort struct {
	Auswahl []struct {
		Nachricht nachricht `json:"message"`
	} `json:"choices"`
	Fehler *struct {
		Meldung string `json:"message"`
	} `json:"error"`
}

// sende schickt eine Anfrage an /v1/chat/completions und liefert den Rumpf.
func (k *KI) sende(ctx context.Context, anfrageRumpf any) ([]byte, error) {
	rumpf, _ := json.Marshal(anfrageRumpf)
	anfrage, err := http.NewRequestWithContext(ctx, http.MethodPost, k.Adresse+"/v1/chat/completions", bytes.NewReader(rumpf))
	if err != nil {
		return nil, err
	}
	anfrage.Header.Set("Content-Type", "application/json")
	antwort, err := k.Klient.Do(anfrage)
	if err != nil {
		return nil, fmt.Errorf("Sprachmodell nicht erreichbar: %w", err)
	}
	defer antwort.Body.Close()
	daten, err := io.ReadAll(antwort.Body)
	if err != nil {
		return nil, err
	}
	if antwort.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Sprachmodell antwortet %d: %s", antwort.StatusCode, kurz(string(daten)))
	}
	return daten, nil
}

// Fragt das Modell und erwartet ein JSON-Objekt zurueck.
func (k *KI) FrageJSON(ctx context.Context, anweisung, auftrag string, ziel any) error {
	daten, err := k.sende(ctx, chatAnfrage{
		Modell: k.Modell,
		Nachrichten: []nachricht{
			{Rolle: "system", Inhalt: anweisung},
			{Rolle: "user", Inhalt: auftrag},
		},
		Temperatur: 0.7,
		Format:     map[string]any{"type": "json_object"},
		Vorlage:    nichtDenken,
	})
	if err != nil {
		return err
	}
	var a chatAntwort
	if err := json.Unmarshal(daten, &a); err != nil {
		return fmt.Errorf("Antwort unlesbar: %w", err)
	}
	if a.Fehler != nil {
		return fmt.Errorf("Sprachmodell: %s", a.Fehler.Meldung)
	}
	if len(a.Auswahl) == 0 {
		return fmt.Errorf("Sprachmodell: leere Antwort")
	}
	text := schaeleJSON(a.Auswahl[0].Nachricht.Inhalt)
	if err := json.Unmarshal([]byte(text), ziel); err != nil {
		return fmt.Errorf("Modellantwort ist kein brauchbares JSON: %w (%s)", err, kurz(text))
	}
	return nil
}

// Manche Modelle legen das JSON in einen Codeblock oder schreiben davor.
func schaeleJSON(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "```"); i >= 0 {
		rest := s[i+3:]
		if j := strings.Index(rest, "\n"); j >= 0 {
			rest = rest[j+1:]
		}
		if j := strings.Index(rest, "```"); j >= 0 {
			rest = rest[:j]
		}
		s = strings.TrimSpace(rest)
	}
	anfang := strings.IndexAny(s, "{[")
	if anfang > 0 {
		s = s[anfang:]
	}
	ende := strings.LastIndexAny(s, "}]")
	if ende >= 0 && ende < len(s)-1 {
		s = s[:ende+1]
	}
	return s
}

func kurz(s string) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\n", " ")
	if len(s) > 300 {
		return s[:300] + "…"
	}
	return s
}

func (k *KI) Erreichbar(ctx context.Context) (bool, []string) {
	anfrage, err := http.NewRequestWithContext(ctx, http.MethodGet, k.Adresse+"/v1/models", nil)
	if err != nil {
		return false, nil
	}
	antwort, err := k.Klient.Do(anfrage)
	if err != nil {
		return false, nil
	}
	defer antwort.Body.Close()
	var d struct {
		Modelle []struct {
			Name string `json:"id"`
		} `json:"data"`
	}
	if json.NewDecoder(antwort.Body).Decode(&d) != nil {
		return false, nil
	}
	namen := []string{}
	for _, m := range d.Modelle {
		namen = append(namen, m.Name)
	}
	return true, namen
}
