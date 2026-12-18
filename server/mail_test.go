package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"net/url"
	"os"
	"strings"
	"testing"
)

// relaisFactice : serveur SMTP sans mot de passe ni chiffrement, comme le
// relais d'e-mails de pi-appliance (EHLO sans STARTTLS) ; « refus » est la
// réponse donnée après DATA (vide : 250).
type relaisFactice struct {
	ln     net.Listener
	refus  string
	recus  chan string
	rcptTo chan string
	// auth : identification demandée (AUTH PLAIN annoncée) ; motDePasse :
	// celui accepté, utilisateur « boite@exemple.org ».
	auth       bool
	motDePasse string
}

func nouveauRelais(t *testing.T, refus string) *relaisFactice {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	r := &relaisFactice{ln: ln, refus: refus, recus: make(chan string, 4), rcptTo: make(chan string, 4)}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go r.servir(c)
		}
	}()
	return r
}

func (r *relaisFactice) servir(c net.Conn) {
	defer c.Close()
	l := bufio.NewReader(c)
	io.WriteString(c, "220 relais factice\r\n")
	for {
		ligne, err := l.ReadString('\n')
		if err != nil {
			return
		}
		verbe := strings.ToUpper(strings.Fields(ligne + " x")[0])
		switch verbe {
		case "EHLO", "HELO":
			if r.auth {
				io.WriteString(c, "250-pi-appliance\r\n250 AUTH PLAIN\r\n")
			} else {
				io.WriteString(c, "250 pi-appliance\r\n")
			}
		case "AUTH":
			champs := strings.Fields(ligne)
			d, _ := base64.StdEncoding.DecodeString(champs[len(champs)-1])
			if r.auth && string(d) == "\x00boite@exemple.org\x00"+r.motDePasse {
				io.WriteString(c, "235 identifié\r\n")
			} else {
				io.WriteString(c, "535 5.7.8 identification refusée\r\n")
			}
		case "MAIL", "RSET", "NOOP":
			io.WriteString(c, "250 ok\r\n")
		case "RCPT":
			r.rcptTo <- strings.TrimSpace(ligne)
			io.WriteString(c, "250 ok\r\n")
		case "DATA":
			io.WriteString(c, "354 terminez par une ligne avec un point\r\n")
			var b bytes.Buffer
			for {
				x, err := l.ReadString('\n')
				if err != nil {
					return
				}
				if strings.TrimRight(x, "\r\n") == "." {
					break
				}
				b.WriteString(strings.TrimPrefix(x, "."))
			}
			if r.refus != "" {
				io.WriteString(c, r.refus+"\r\n")
				continue
			}
			r.recus <- b.String()
			io.WriteString(c, "250 envoyé\r\n")
		case "QUIT":
			io.WriteString(c, "221 au revoir\r\n")
			return
		default:
			io.WriteString(c, "502 commande inconnue\r\n")
		}
	}
}

func (r *relaisFactice) config() config {
	h, p, _ := net.SplitHostPort(r.ln.Addr().String())
	return config{SMTPHote: h, SMTPPort: p, Expediteur: "nautilink@moulard.org"}
}

// TestEnvoiMailParLeRelais : l'e-mail d'invitation tel que le serveur
// l'écrit passe par un relais comme celui de pi-appliance, sujet et texte
// lisibles (TODO-4.22).
func TestEnvoiMailParLeRelais(t *testing.T) {
	r := nouveauRelais(t, "")
	sujet := "NautiLink : Gaëlle Navigatrice vous invite à suivre ses navigations"
	texte := "Bonjour,\n\nPour accepter, ouvrez ce lien :\n\nhttps://exemple.org/nautilink/invitation?jeton=abc\n\n.ligne qui commence par un point\n"
	if err := envoyerMail(r.config(), "lea@exemple.org", sujet, texte); err != nil {
		t.Fatalf("envoi : %v", err)
	}
	if rcpt := <-r.rcptTo; !strings.Contains(rcpt, "<lea@exemple.org>") {
		t.Fatalf("destinataire : %s", rcpt)
	}
	m, err := mail.ReadMessage(strings.NewReader(<-r.recus))
	if err != nil {
		t.Fatal(err)
	}
	s, err := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject"))
	if err != nil || s != sujet {
		t.Fatalf("sujet : %q %v", s, err)
	}
	if m.Header.Get("From") != "NautiLink <nautilink@moulard.org>" {
		t.Fatalf("en-têtes : %v", m.Header)
	}
	// D-215 (TODO-4.29) : texte brut toujours joint, puis HTML avec le logo
	// joint (multipart/related, Content-ID), pied de page avec le lien.
	parties := partiesMail(t, m.Header.Get("Content-Type"), m.Body)
	if len(parties) != 3 {
		t.Fatalf("parties : %d", len(parties))
	}
	if p := parties[0]; !strings.HasPrefix(p.typ, "text/plain; charset=utf-8") ||
		strings.ReplaceAll(p.corps, "\r\n", "\n") != texte+"\n--\nNautiLink · https://nautilink.org\n" {
		t.Fatalf("texte : %q %q", p.typ, p.corps)
	}
	if p := parties[1]; !strings.HasPrefix(p.typ, "text/html") || !strings.Contains(p.corps, `<img src="cid:logo@nautilink.org"`) ||
		!strings.Contains(p.corps, `<a href="https://nautilink.org"`) ||
		!strings.Contains(p.corps, `<a href="https://exemple.org/nautilink/invitation?jeton=abc"`) {
		t.Fatalf("HTML : %q", p.corps)
	}
	if p := parties[2]; p.typ != "image/png; name=\"logo-nautilink.png\"" || p.cid != "<logo@nautilink.org>" || !bytes.Equal([]byte(p.corps), logoMail()) {
		t.Fatalf("logo : %q %q %d octets", p.typ, p.cid, len(p.corps))
	}
}

type partieMail struct{ typ, cid, corps string }

// partiesMail : parties feuilles d'un e-mail multipart, décodées (le paquet
// mime/multipart décode le quoted-printable ; le base64 est décodé ici).
func partiesMail(t *testing.T, typ string, corps io.Reader) []partieMail {
	t.Helper()
	media, params, err := mime.ParseMediaType(typ)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(media, "multipart/") {
		b, _ := io.ReadAll(corps)
		return []partieMail{{typ: typ, corps: string(b)}}
	}
	var l []partieMail
	r := multipart.NewReader(corps, params["boundary"])
	for {
		p, err := r.NextPart()
		if err == io.EOF {
			return l
		}
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(p.Header.Get("Content-Type"), "multipart/") {
			l = append(l, partiesMail(t, p.Header.Get("Content-Type"), p)...)
			continue
		}
		var b []byte
		if p.Header.Get("Content-Transfer-Encoding") == "base64" {
			b, err = io.ReadAll(base64.NewDecoder(base64.StdEncoding, p))
		} else {
			b, err = io.ReadAll(p)
		}
		if err != nil {
			t.Fatal(err)
		}
		l = append(l, partieMail{p.Header.Get("Content-Type"), p.Header.Get("Content-ID"), string(b)})
	}
}

// TestCourrielJournalise : chaque envoi est inscrit dans les journaux
// techniques, réussi ou refusé avec la réponse du relais (limite de
// 60 e-mails par heure du Pi, relais non ouvert…), sans l'adresse entière.
func TestCourrielJournalise(t *testing.T) {
	var journal bytes.Buffer
	log.SetOutput(&journal)
	defer log.SetOutput(os.Stderr)
	for _, c := range []struct{ refus, attendu string }{
		{"", "remis au relais"},
		{"451 envoi impossible pour le moment : trop d'e-mails envoyés dans l'heure, réessayez plus tard", "non envoyé : 451 envoi impossible"},
	} {
		journal.Reset()
		r := nouveauRelais(t, c.refus)
		cfg := r.config()
		a := &app{cfg: cfg, mailSynchrone: true}
		a.envoyer = func(dest string, copie []string, sujet, texte, html, desab string) error {
			return envoyerSMTP(smtpDeConfig(cfg), dest, copie, sujet, texte, html, desab)
		}
		a.courriel("lea@exemple.org", "fr", "NautiLink : Gaëlle vous invite à suivre ses navigations", "Bonjour\n")
		j := journal.String()
		if !strings.Contains(j, "e-mail « NautiLink : Gaëlle vous invite à suivre ses navigations » (@exemple.org) "+c.attendu) {
			t.Fatalf("journal : %s", j)
		}
		if strings.Contains(j, "lea@") {
			t.Fatalf("adresse entière dans le journal : %s", j)
		}
	}
	a := &app{cfg: config{}, mailSynchrone: true}
	a.envoyer = func(dest string, copie []string, sujet, texte, html, desab string) error {
		return envoyerSMTP(smtpDeConfig(config{}), dest, copie, sujet, texte, html, desab)
	}
	journal.Reset()
	a.courriel("lea@exemple.org", "fr", "Essai", "Bonjour\n")
	if !strings.Contains(journal.String(), "non réglé (NAUTILINK_SMTP_HOTE") {
		t.Fatalf("sans relais : %s", journal.String())
	}
}

// TestEnvoiSMTPIdentifie : serveur d'une messagerie avec utilisateur et mot
// de passe (D-205, RG-ADM-11) : AUTH PLAIN, Message-ID au domaine de
// l'expéditeur ; mot de passe faux : errIdentificationSMTP.
func TestEnvoiSMTPIdentifie(t *testing.T) {
	r := nouveauRelais(t, "")
	r.auth, r.motDePasse = true, "secret"
	cfg := r.config()
	reg := reglageSMTP{Hote: cfg.SMTPHote, Port: cfg.SMTPPort, Utilisateur: "boite@exemple.org", MotDePasse: "secret", Expediteur: "nautilink@nautilink.org"}
	if err := verifierSMTP(reg); err != nil {
		t.Fatalf("vérification : %v", err)
	}
	if err := envoyerSMTP(reg, "lea@exemple.org", nil, "Essai", "Bonjour\n", "", ""); err != nil {
		t.Fatalf("envoi : %v", err)
	}
	<-r.rcptTo
	m, err := mail.ReadMessage(strings.NewReader(<-r.recus))
	if err != nil {
		t.Fatal(err)
	}
	if m.Header.Get("From") != "NautiLink <nautilink@nautilink.org>" || !strings.HasSuffix(m.Header.Get("Message-ID"), "@nautilink.org>") {
		t.Fatalf("en-têtes : %v", m.Header)
	}
	reg.MotDePasse = "faux"
	var id errIdentificationSMTP
	if err := verifierSMTP(reg); !errors.As(err, &id) || !strings.Contains(messageEchecSMTP(err), "refuse l'utilisateur ou le mot de passe") {
		t.Fatalf("mot de passe faux : %v", err)
	}
	// serveur injoignable
	if err := verifierSMTP(reglageSMTP{Hote: "127.0.0.1", Port: "1", Expediteur: "a@b.c"}); err == nil || !strings.Contains(err.Error(), "injoignable") {
		t.Fatalf("injoignable : %v", err)
	}
}

// TestEnvoiSMTPCopie : adresses en copie (D-316) : destinataires du
// relais, en-têtes Cc et Reply-To ; adresse en copie invalide refusée.
func TestEnvoiSMTPCopie(t *testing.T) {
	r := nouveauRelais(t, "")
	cfg := r.config()
	if err := envoyerSMTP(smtpDeConfig(cfg), "lea@exemple.org", []string{"admin@exemple.org"}, "Essai", "Bonjour\n", "", ""); err != nil {
		t.Fatalf("envoi : %v", err)
	}
	if a, b := <-r.rcptTo, <-r.rcptTo; !strings.Contains(a, "<lea@exemple.org>") || !strings.Contains(b, "<admin@exemple.org>") {
		t.Fatalf("destinataires : %q %q", a, b)
	}
	m, err := mail.ReadMessage(strings.NewReader(<-r.recus))
	if err != nil {
		t.Fatal(err)
	}
	if m.Header.Get("To") != "lea@exemple.org" || m.Header.Get("Cc") != "admin@exemple.org" || m.Header.Get("Reply-To") != "admin@exemple.org" {
		t.Fatalf("en-têtes : %v", m.Header)
	}
	if err := envoyerSMTP(smtpDeConfig(cfg), "lea@exemple.org", []string{"x\r\nBcc: y@z.org"}, "Essai", "Bonjour\n", "", ""); err == nil {
		t.Fatal("adresse en copie invalide acceptée")
	}
}

// TestLireReglageSMTP : champs du formulaire de l'écran « Réglages ».
func TestLireReglageSMTP(t *testing.T) {
	req := func(v map[string]string) *http.Request {
		f := url.Values{}
		for k, x := range v {
			f.Set(k, x)
		}
		r := httptest.NewRequest("POST", "/", strings.NewReader(f.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return r
	}
	n, err := lireReglageSMTP(req(map[string]string{"hote": " SSL0.ovh.net ", "port": "465", "utilisateur": "nautilink@nautilink.org", "motdepasse": "x"}), reglageSMTP{}, false)
	if err != nil || n.Hote != "ssl0.ovh.net" || n.Expediteur != "nautilink@nautilink.org" {
		t.Fatalf("OVH : %+v %v", n, err)
	}
	// mot de passe vide : celui déjà enregistré, pour le même utilisateur
	avant := reglageSMTP{Utilisateur: "nautilink@nautilink.org", MotDePasse: "ancien"}
	if n, err := lireReglageSMTP(req(map[string]string{"hote": "ssl0.ovh.net", "port": "587", "utilisateur": "nautilink@nautilink.org"}), avant, true); err != nil || n.MotDePasse != "ancien" {
		t.Fatalf("mot de passe gardé : %+v %v", n, err)
	}
	for _, v := range []map[string]string{
		{"hote": "ssl0.ovh.net", "port": "465", "utilisateur": "autre@nautilink.org"}, // mot de passe absent
		{"hote": "https://ssl0.ovh.net", "port": "465", "expediteur": "a@b.c"},
		{"hote": "ssl0.ovh.net", "port": "0", "expediteur": "a@b.c"},
		{"hote": "ssl0.ovh.net", "port": "465", "expediteur": "pas une adresse"},
		{"hote": "ssl0.ovh.net", "port": "465", "utilisateur": "a@b.c", "motdepasse": "x\r\nRCPT"},
	} {
		if _, err := lireReglageSMTP(req(v), avant, true); err == nil {
			t.Errorf("%v accepté", v)
		}
	}
}
