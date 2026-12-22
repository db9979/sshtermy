package agent

import (
	"context"
	"errors"

	"github.com/db9979/sshtermy/internal/llm"
)

// GameText: kurzer Text für das Spiel. system und user kommen fertig aus dem
// Spiel; Terminalinhalt, Verbindungen und Hausregeln sind nie dabei.
func (a *Agent) GameText(ctx context.Context, system, user string, tokens int) (string, error) {
	r, err := a.C.CompleteResult(ctx, []llm.Message{{Role: "system", Content: system}, {Role: "user", Content: user}},
		llm.Opts{MaxTokens: 3*tokens + 256, Temperature: 0.8, NoThink: true, Fast: tokens < 200, Task: TaskGame}) // Luft für Modelle, die trotzdem erst denken
	if err != nil {
		return "", err
	}
	s := stripThink(r.Content)
	if s == "" {
		return "", errors.New("leere Antwort")
	}
	return s, nil
}
