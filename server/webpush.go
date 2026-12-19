package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/crypto/hkdf"
)

// Notifications Web Push de l'Application web (RG-IOS-06, RG-AND-08,
// D-414, TODO-6.81) : l'ami abonne son navigateur Internet (service worker
// sw.js) ; le serveur garde l'abonnement (table abonnements_web_push) et
// envoie, comme aux téléphones, SOS, début, fin, nouvelle photo, alerte de
// retard et sa fin, selon les mêmes préférences (colonnePush). Message
// chiffré selon RFC 8291 (aes128gcm), signé VAPID (RFC 8292) avec la clé
// de NAUTILINK_VAPID_PRIVEE ; sans elle, rien n'est proposé ni envoyé.

// cleVapid : clé VAPID (P-256) ; publique : point non compressé en
// base64url, donné au navigateur Internet (applicationServerKey).
type cleVapid struct {
	privee   *ecdsa.PrivateKey
	publique string
	sujet    string
}

// lireCleVapid : clé privée VAPID en base64url (32 octets, format de
// « web-push generate-vapid-keys ») ; vide : Web Push désactivé.
func lireCleVapid(privee, sujet string) (*cleVapid, error) {
	privee = strings.TrimSpace(privee)
	if privee == "" {
		return nil, nil
	}
	d, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(privee, "="))
	if err != nil || len(d) != 32 {
		return nil, fmt.Errorf("NAUTILINK_VAPID_PRIVEE : 32 octets en base64url attendus")
	}
	k, err := ecdh.P256().NewPrivateKey(d)
	if err != nil {
		return nil, fmt.Errorf("NAUTILINK_VAPID_PRIVEE : %w", err)
	}
	pub := k.PublicKey().Bytes()
	e := &ecdsa.PrivateKey{D: new(big.Int).SetBytes(d)}
	e.Curve = elliptic.P256()
	e.X, e.Y = new(big.Int).SetBytes(pub[1:33]), new(big.Int).SetBytes(pub[33:])
	if sujet == "" {
		sujet = "mailto:contact@nautilink.org"
	}
	return &cleVapid{privee: e, publique: base64.RawURLEncoding.EncodeToString(pub), sujet: sujet}, nil
}

// abonnementWeb : abonnement du navigateur Internet (PushSubscription).
type abonnementWeb struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

// jetonWeb : abonnement en une chaîne, passé comme le jeton d'un téléphone.
func (s abonnementWeb) jeton() string {
	return s.Endpoint + "\n" + s.Keys.P256dh + "\n" + s.Keys.Auth
}

func abonnementDeJeton(j string) (abonnementWeb, bool) {
	var s abonnementWeb
	l := strings.Split(j, "\n")
	if len(l) != 3 {
		return s, false
	}
	s.Endpoint, s.Keys.P256dh, s.Keys.Auth = l[0], l[1], l[2]
	return s, true
}

// valide : adresse https et clés du navigateur Internet lisibles.
func (s abonnementWeb) valide() bool {
	u, err := url.Parse(s.Endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || len(s.Endpoint) > 2000 || !servicePushConnu(u.Hostname()) {
		return false
	}
	p, err1 := base64.RawURLEncoding.DecodeString(strings.TrimRight(s.Keys.P256dh, "="))
	a, err2 := base64.RawURLEncoding.DecodeString(strings.TrimRight(s.Keys.Auth, "="))
	if err1 != nil || err2 != nil || len(a) != 16 {
		return false
	}
	_, err = ecdh.P256().NewPublicKey(p)
	return err == nil
}

// chiffrerWebPush : contenu chiffré aes128gcm (RFC 8188, RFC 8291).
func chiffrerWebPush(s abonnementWeb, contenu []byte) ([]byte, error) {
	p, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(s.Keys.P256dh, "="))
	if err != nil {
		return nil, err
	}
	secretAuth, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(s.Keys.Auth, "="))
	if err != nil {
		return nil, err
	}
	ua, err := ecdh.P256().NewPublicKey(p)
	if err != nil {
		return nil, err
	}
	as, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	partage, err := as.ECDH(ua)
	if err != nil {
		return nil, err
	}
	info := append(append([]byte("WebPush: info\x00"), p...), as.PublicKey().Bytes()...)
	ikm := make([]byte, 32)
	if _, err := io.ReadFull(hkdf.New(sha256.New, partage, secretAuth, info), ikm); err != nil {
		return nil, err
	}
	sel := make([]byte, 16)
	if _, err := rand.Read(sel); err != nil {
		return nil, err
	}
	cek, nonce := make([]byte, 16), make([]byte, 12)
	if _, err := io.ReadFull(hkdf.New(sha256.New, ikm, sel, []byte("Content-Encoding: aes128gcm\x00")), cek); err != nil {
		return nil, err
	}
	if _, err := io.ReadFull(hkdf.New(sha256.New, ikm, sel, []byte("Content-Encoding: nonce\x00")), nonce); err != nil {
		return nil, err
	}
	bloc, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(bloc)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.Write(sel)
	_ = binary.Write(&b, binary.BigEndian, uint32(4096))
	cle := as.PublicKey().Bytes()
	b.WriteByte(byte(len(cle)))
	b.Write(cle)
	b.Write(gcm.Seal(nil, nonce, append(contenu, 2), nil)) // dernier (seul) enregistrement
	return b.Bytes(), nil
}

// enteteVapid : « Authorization: vapid t=…, k=… » pour l'adresse [endpoint].
func (c *cleVapid) entete(endpoint string, h time.Time) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	b64 := base64.RawURLEncoding
	tete := b64.EncodeToString([]byte(`{"typ":"JWT","alg":"ES256"}`))
	corps, _ := json.Marshal(map[string]any{"aud": u.Scheme + "://" + u.Host, "exp": h.Add(12 * time.Hour).Unix(), "sub": c.sujet})
	signe := tete + "." + b64.EncodeToString(corps)
	empreinte := sha256.Sum256([]byte(signe))
	r, s, err := ecdsa.Sign(rand.Reader, c.privee, empreinte[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return "vapid t=" + signe + "." + b64.EncodeToString(sig) + ", k=" + c.publique, nil
}

// envoyerWebPush : notification au navigateur Internet ; 404 ou 410 :
// abonnement périmé, oublié.
func (p *envoiPush) envoyerWebPush(ctx context.Context, jeton string, m messagePush) error {
	s, ok := abonnementDeJeton(jeton)
	if p.vapid == nil || !ok {
		return nil
	}
	lien := p.adresse + "/"
	if m.NavigationID != "" {
		lien = p.adresse + "/navigations/" + m.NavigationID
	}
	contenu, _ := json.Marshal(map[string]string{"titre": m.Titre, "texte": m.Texte, "type": m.Type, "lien": lien})
	corps, err := chiffrerWebPush(s, contenu)
	if err != nil {
		return err
	}
	auth, err := p.vapid.entete(s.Endpoint, time.Now())
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.Endpoint, bytes.NewReader(corps))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", auth)
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("TTL", "86400")
	if m.Type == "sos" || m.Type == "retard" {
		req.Header.Set("Urgency", "high")
	}
	code, b, err := p.poster(req)
	switch {
	case err != nil:
		return err
	case code == http.StatusNotFound || code == http.StatusGone:
		return errJetonPerime
	case code >= 300:
		return errors.New("Web Push : " + fmt.Sprint(code) + " " + string(b))
	}
	return nil
}

// servicesPush : domaines des services de push des navigateurs (Google,
// Mozilla, Apple, Microsoft) ; tout autre hôte est refusé (TODO-4.78).
var servicesPush = []string{"fcm.googleapis.com", "android.googleapis.com", "push.services.mozilla.com", "push.apple.com", "notify.windows.com"}

func servicePushConnu(hote string) bool {
	hote = strings.ToLower(hote)
	for _, d := range servicesPush {
		if hote == d || strings.HasSuffix(hote, "."+d) {
			return true
		}
	}
	return false
}
