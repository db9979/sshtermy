package llm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
)

// maxImage: größte Antwort mit einem Bild (Base64, reichlich für 2048²).
const maxImage = 48 << 20

// Image lässt eine Bild-KI ein Bild malen: POST {base}/images/generations im
// OpenAI-Format, wie es auch LiteLLM, vLLM, LocalAI und stable-diffusion.cpp
// anbieten. cfg.Model ist das Bildmodell. Zurück kommt die Bilddatei; auf
// Adressen verweist die Antwort nicht, damit nichts Fremdes geladen wird.
func Image(ctx context.Context, cfg domain.LLMConfig, prompt string, w, h int) ([]byte, error) {
	if err := Check(cfg); err != nil {
		return nil, err
	}
	switch {
	case cfg.Privacy == PrivacyOff:
		return nil, ErrAIOff
	case cfg.Privacy == PrivacyLocal && !IsOwnEndpoint(cfg.BaseURL, cfg.OwnHosts):
		return nil, ErrAIOff
	}
	body := map[string]any{"model": cfg.Model, "prompt": prompt, "n": 1, "size": fmt.Sprintf("%dx%d", w, h), "response_format": "b64_json"}
	st, raw, err := postImage(ctx, cfg, body)
	if err == nil && st == http.StatusBadRequest && rejects(st, raw, "response_format") {
		delete(body, "response_format") // neuere OpenAI-Modelle kennen das Feld nicht
		st, raw, err = postImage(ctx, cfg, body)
	}
	if err != nil {
		return nil, err
	}
	if st/100 != 2 {
		if m := apiError(raw); m != "" {
			return nil, fmt.Errorf("HTTP %d: %s", st, m)
		}
		return nil, fmt.Errorf("HTTP %d", st)
	}
	var r struct {
		Data []struct {
			B64 string `json:"b64_json"`
		} `json:"data"`
	}
	if json.Unmarshal(raw, &r) != nil || len(r.Data) == 0 || r.Data[0].B64 == "" {
		return nil, errors.New(i18n.T("Die Bild-KI hat kein Bild geschickt"))
	}
	return base64.StdEncoding.DecodeString(r.Data[0].B64)
}

func postImage(ctx context.Context, cfg domain.LLMConfig, body any) (int, []byte, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL(cfg)+"/images/generations", bytes.NewReader(raw))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	setAuth(req, cfg)
	remember(cfg, req.URL.Host, raw)
	cl := httpClient(cfg)
	cl.Timeout = 0 // Malen dauert Minuten, die Grenze setzt ctx
	resp, err := cl.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err = io.ReadAll(io.LimitReader(resp.Body, maxImage))
	return resp.StatusCode, raw, err
}
