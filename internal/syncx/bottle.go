package syncx

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/vault"
)

// Bausteine für die Runde in Deimelis (internal/rpg/round): Schlüssel aus
// einem erzeugten Code, alle Spieldateien einer Ablage, kurze Texte zum
// Verschicken.

// CodeKey: Schlüssel aus einem zufällig erzeugten Code (rund 80 Bit). Ohne
// Ablage gibt es keinen Ort für ein eigenes Salz, darum steht es fest; das
// geht nur, weil der Code nie von Menschen gewählt ist.
func CodeKey(code string) *Key {
	salt := sha256.Sum256([]byte("sshtermy/v1/deimelis/runde"))
	kdf := vault.KDFParams{Alg: "argon2id", Salt: salt[:16], Time: 3, MemoryKiB: 64 * 1024, Threads: 4}
	dek := kdf.Derive([]byte(code))
	return &Key{DEK: dek, ID: keyID(dek)}
}

// GameID: Kennung aus einem Namen, ohne den Schlüssel nicht zu erraten.
func (k *Key) GameID(name string) string {
	m := hmac.New(sha256.New, k.sub("game-id"))
	m.Write([]byte(name))
	return hex.EncodeToString(m.Sum(nil)[:12])
}

// Games: alle lesbaren Spieldateien dieses Schlüssels, höchstens n. Fremde,
// beschädigte und zu große werden übergangen.
func Games(ctx context.Context, a ArchiveStore, k *Key, n, maxSize int) ([]ArchiveItem, error) {
	names, err := a.List(ctx)
	if err != nil {
		return nil, err
	}
	var out []ArchiveItem
	for _, name := range names {
		if !strings.HasPrefix(name, gameLetter+"-"+gameDay.Format("20060102")+"-") || len(out) >= n {
			continue
		}
		raw, err := a.Get(ctx, name)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil || len(raw) > 2*maxSize {
			continue
		}
		if it, err := openItem(k, name, raw); err == nil && it.Kind == KindGame && len(it.Data) <= maxSize {
			out = append(out, *it)
		}
	}
	return out, nil
}

// TaleName: Dateiname des Abenteuers id.
func TaleName(k *Key, id string) string { return ArchiveName(k, KindTale, id, taleDay) }

// PutTale legt ein Abenteuer ab (überschreibt).
func PutTale(ctx context.Context, a ArchiveStore, k *Key, id string, data []byte) error {
	name := TaleName(k, id)
	blob, err := sealItem(k, name, ArchiveItem{Kind: KindTale, ID: id, Taken: taleDay, Data: data})
	if err != nil {
		return err
	}
	return a.Put(ctx, name, blob)
}

// Tales: lesbare Abenteuer dieses Schlüssels, höchstens n. Anders als bei
// Games zählt jeder Abruf, denn die Dateien sind groß.
func Tales(ctx context.Context, a ArchiveStore, k *Key, n, maxSize int) ([]ArchiveItem, error) {
	names, err := a.List(ctx)
	if err != nil {
		return nil, err
	}
	var out []ArchiveItem
	for _, name := range names {
		if !strings.HasPrefix(name, gameLetter+"-"+taleDay.Format("20060102")+"-") {
			continue
		}
		if n--; n < 0 {
			break
		}
		raw, err := a.Get(ctx, name)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil || len(raw) > 3*maxSize { // zweimal Base64
			continue
		}
		if it, err := openItem(k, name, raw); err == nil && it.Kind == KindTale && len(it.Data) <= maxSize {
			out = append(out, *it)
		}
	}
	return out, nil
}

const aadBottle = "sshtermy/v1/deimelis/flaschenpost"

var errBottle = errors.New(i18n.T("Archivdatei beschädigt oder verändert"))

// SealBottle: Daten gepackt und verschlüsselt als Text.
func (k *Key) SealBottle(data []byte) (string, error) {
	var buf bytes.Buffer
	w, err := flate.NewWriter(&buf, flate.BestCompression)
	if err != nil {
		return "", err
	}
	if _, err := w.Write(data); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	bk := k.sub("bottle")
	defer vault.Wipe(bk)
	n, ct, err := vault.SealGCM(bk, buf.Bytes(), []byte(aadBottle))
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(append(n, ct...)), nil
}

// OpenBottle: Gegenstück zu SealBottle, höchstens maxSize Bytes Inhalt.
func (k *Key) OpenBottle(s string, maxSize int) ([]byte, error) {
	const nonceLen = 12
	if len(s) > 2*maxSize {
		return nil, errBottle
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || len(raw) <= nonceLen {
		return nil, errBottle
	}
	bk := k.sub("bottle")
	defer vault.Wipe(bk)
	packed, err := vault.OpenGCM(bk, raw[:nonceLen], raw[nonceLen:], []byte(aadBottle))
	if err != nil {
		return nil, errBottle
	}
	data, err := io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(packed)), int64(maxSize)+1))
	if err != nil || len(data) > maxSize {
		return nil, errBottle
	}
	return data, nil
}
