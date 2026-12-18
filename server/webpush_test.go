package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/hkdf"
)

// navigateurPush : abonnement d'un navigateur Internet d'essai, qui sait
// déchiffrer ce qu'il reçoit (RFC 8291).
type navigateurPush struct {
	cle  *ecdh.PrivateKey
	auth []byte
}

func nouveauNavigateurPush(t *testing.T, endpoint string) (*navigateurPush, abonnementWeb) {
	k, _ := ecdh.P256().GenerateKey(rand.Reader)
	n := &navigateurPush{cle: k, auth: make([]byte, 16)}
	_, _ = rand.Read(n.auth)
	var ab abonnementWeb
	ab.Endpoint = endpoint
	ab.Keys.P256dh = base64.RawURLEncoding.EncodeToString(k.PublicKey().Bytes())
	ab.Keys.Auth = base64.RawURLEncoding.EncodeToString(n.auth)
	return n, ab
}

func (n *navigateurPush) dechiffrer(t *testing.T, b []byte) map[string]string {
	t.Helper()
	sel, lg := b[:16], int(b[20])
	as, err := ecdh.P256().NewPublicKey(b[21 : 21+lg])
	if err != nil {
		t.Fatal(err)
	}
	partage, _ := n.cle.ECDH(as)
	info := append(append([]byte("WebPush: info\x00"), n.cle.PublicKey().Bytes()...), as.Bytes()...)
	ikm, cek, nonce := make([]byte, 32), make([]byte, 16), make([]byte, 12)
	_, _ = io.ReadFull(hkdf.New(sha256.New, partage, n.auth, info), ikm)
	_, _ = io.ReadFull(hkdf.New(sha256.New, ikm, sel, []byte("Content-Encoding: aes128gcm\x00")), cek)
	_, _ = io.ReadFull(hkdf.New(sha256.New, ikm, sel, []byte("Content-Encoding: nonce\x00")), nonce)
	bl, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(bl)
	clair, err := gcm.Open(nil, nonce, b[21+lg:], nil)
	if err != nil || clair[len(clair)-1] != 2 {
		t.Fatalf("déchiffrement : %v", err)
	}
	var m map[string]string
	if err := json.Unmarshal(clair[:len(clair)-1], &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func cleVapidEssai(t *testing.T) *cleVapid {
	k, _ := ecdh.P256().GenerateKey(rand.Reader)
	c, err := lireCleVapid(base64.RawURLEncoding.EncodeToString(k.Bytes()), "")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// TestWebPushChiffrement : contenu chiffré lisible par le seul navigateur
// abonné ; en-tête VAPID ; abonnement valide seulement en https.
func TestWebPushChiffrement(t *testing.T) {
	if c, err := lireCleVapid("", ""); c != nil || err != nil {
		t.Error("sans clé : Web Push actif")
	}
	if _, err := lireCleVapid("courte", ""); err == nil {
		t.Error("clé invalide acceptée")
	}
	n, ab := nouveauNavigateurPush(t, "https://fcm.googleapis.com/fcm/send/a")
	if !ab.valide() {
		t.Error("abonnement refusé")
	}
	if x := ab; func() bool { x.Endpoint = "http://fcm.googleapis.com/fcm/send/a"; return x.valide() }() {
		t.Error("adresse http acceptée")
	}
	for _, e := range []string{"https://push.exemple.org/a", "https://fcm.googleapis.com.exemple.org/a", "https://127.0.0.1/a"} {
		if x := ab; func() bool { x.Endpoint = e; return x.valide() }() {
			t.Error("service de push inconnu accepté :", e)
		}
	}
	for _, e := range []string{"https://updates.push.services.mozilla.com/wpush/v2/a", "https://web.push.apple.com/a", "https://wns2-par02p.notify.windows.com/w/?token=a"} {
		if x := ab; func() bool { x.Endpoint = e; return !x.valide() }() {
			t.Error("service de push connu refusé :", e)
		}
	}
	if s, ok := abonnementDeJeton(ab.jeton()); !ok || s != ab {
		t.Error("jeton de l'abonnement")
	}
	b, err := chiffrerWebPush(ab, []byte(`{"titre":"SOS — Alizé"}`))
	if err != nil {
		t.Fatal(err)
	}
	if m := n.dechiffrer(t, b); m["titre"] != "SOS — Alizé" {
		t.Errorf("contenu : %v", m)
	}
	v := cleVapidEssai(t)
	h, err := v.entete("https://push.exemple.org/a", time.Now())
	if err != nil || !strings.HasPrefix(h, "vapid t=") || !strings.HasSuffix(h, ", k="+v.publique) {
		t.Errorf("en-tête VAPID : %s %v", h, err)
	}
}

// TestNotificationsWebPush : avec PostgreSQL : TODO-6.81 : le navigateur
// Internet abonné d'un ami reçoit la notification de début (lien vers la
// navigation) ; abonnement retiré par le service (410) oublié.
func TestNotificationsWebPush(t *testing.T) {
	e := nouvelEssai(t)
	var mu sync.Mutex
	var recus [][]byte
	code := http.StatusCreated
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("Content-Encoding") != "aes128gcm" || !strings.HasPrefix(r.Header.Get("Authorization"), "vapid ") {
			t.Errorf("en-têtes : %v", r.Header)
		}
		recus = append(recus, b)
		w.WriteHeader(code)
	}))
	defer srv.Close()
	e.a.push = &envoiPush{vapid: cleVapidEssai(t), adresse: "https://exemple.org/nautilink", client: srv.Client(), synchrone: true}
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	ami := e.compte("lea@exemple.org", "Léa")
	e.suivre(nav, ami, "lea@exemple.org", "navigateur", "")
	n, ab := nouveauNavigateurPush(t, srv.URL+"/abonnement")
	e.sql(`INSERT INTO abonnements_web_push (endpoint, utilisateur_id, p256dh, auth)
		SELECT $1, id, $2, $3 FROM utilisateurs WHERE email = 'lea@exemple.org'`, ab.Endpoint, ab.Keys.P256dh, ab.Keys.Auth)
	id, _, _ := e.naviguer(nav, bateau, tel, time.Now().Add(-time.Minute), nil)
	mu.Lock()
	if len(recus) != 1 {
		mu.Unlock()
		t.Fatalf("notifications reçues : %d", len(recus))
	}
	m := n.dechiffrer(t, recus[0])
	mu.Unlock()
	if m["type"] != "debut" || m["lien"] != "https://exemple.org/nautilink/navigations/"+id || !strings.Contains(m["titre"]+m["texte"], "Alizé") {
		t.Errorf("notification : %v", m)
	}
	code = http.StatusGone
	e.a.notifierNavigation(t.Context(), id, "fin", time.Now())
	var reste int
	e.a.b.pool.QueryRow(t.Context(), "SELECT count(*) FROM abonnements_web_push").Scan(&reste)
	if reste != 0 {
		t.Error("abonnement périmé gardé")
	}
}

// TestNotificationSosHorsNavigation : la notification d'un SOS lancé hors
// navigation ouvre la dernière navigation du bateau (RG-SMS-09, D-419).
func TestNotificationSosHorsNavigation(t *testing.T) {
	e := nouvelEssai(t)
	var mu sync.Mutex
	var recus [][]byte
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		recus = append(recus, b)
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	fin := time.Now().Add(-time.Hour)
	e.naviguer(nav, bateau, tel, fin.Add(-3*time.Hour), &fin)
	id, _, _ := e.naviguer(nav, bateau, tel, fin.Add(-time.Minute), &fin)
	e.a.push = &envoiPush{vapid: cleVapidEssai(t), adresse: "https://exemple.org/nautilink", client: srv.Client(), synchrone: true}
	ami := e.compte("lea@exemple.org", "Léa")
	e.suivre(nav, ami, "lea@exemple.org", "navigateur", "")
	n, ab := nouveauNavigateurPush(t, srv.URL+"/abonnement")
	e.sql(`INSERT INTO abonnements_web_push (endpoint, utilisateur_id, p256dh, auth)
		SELECT $1, id, $2, $3 FROM utilisateurs WHERE email = 'lea@exemple.org'`, ab.Endpoint, ab.Keys.P256dh, ab.Keys.Auth)
	if code, r := e.appel("PUT", "/alertes-sos/"+uuid(t), nav, alerteSos(bateau, nil, time.Now(), true)); code != 201 {
		t.Fatalf("SOS : %d %v", code, r)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(recus) == 0 {
		t.Fatal("aucune notification SOS")
	}
	for _, b := range recus {
		if m := n.dechiffrer(t, b); m["type"] != "sos" || m["lien"] != "https://exemple.org/nautilink/navigations/"+id {
			t.Errorf("notification : %v", m)
		}
	}
}
