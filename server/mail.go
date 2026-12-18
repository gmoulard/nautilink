package main

import (
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"
)

// reglageSMTP : serveur d'envoi des e-mails (D-205, RG-ADM-11). Sans
// utilisateur : relais d'e-mails de pi-appliance (D-62), joignable seulement
// par les conteneurs, sans mot de passe (TODO-2.74 de pi-appliance). Avec un
// utilisateur : serveur d'une messagerie (par exemple ssl0.ovh.net), en
// TLS (port 465) ou STARTTLS (autres ports), mot de passe jamais envoyé en
// clair.
type reglageSMTP struct {
	Hote        string `json:"hote"`
	Port        string `json:"port"`
	Utilisateur string `json:"utilisateur,omitempty"`
	MotDePasse  string `json:"mot_de_passe,omitempty"`
	Expediteur  string `json:"expediteur"`
}

// smtpDeConfig : réglage des variables NAUTILINK_SMTP_….
func smtpDeConfig(cfg config) reglageSMTP {
	return reglageSMTP{Hote: cfg.SMTPHote, Port: cfg.SMTPPort, Utilisateur: cfg.SMTPUtilisateur,
		MotDePasse: cfg.SMTPMotDePasse, Expediteur: cfg.Expediteur}
}

// envoyerMail : envoi avec le réglage des variables (commande mail-essai).
func envoyerMail(cfg config, a, sujet, texte string) error {
	return envoyerSMTP(smtpDeConfig(cfg), a, nil, sujet, texte, "", "")
}

const delaiSMTP = 20 * time.Second

// ouvrirSMTP : connexion, chiffrement et identification, sans envoyer
// d'e-mail (aussi la vérification de l'espace administrateur).
func ouvrirSMTP(r reglageSMTP) (*smtp.Client, error) {
	if r.Hote == "" {
		return nil, errors.New("serveur d'envoi des e-mails non réglé (NAUTILINK_SMTP_HOTE ou espace administrateur)")
	}
	port := r.Port
	if port == "" {
		port = "25"
	}
	adresse := net.JoinHostPort(r.Hote, port)
	tlsCfg := &tls.Config{ServerName: r.Hote, MinVersion: tls.VersionTLS12}
	var conn net.Conn
	var err error
	d := &net.Dialer{Timeout: delaiSMTP}
	if port == "465" {
		conn, err = tls.DialWithDialer(d, "tcp", adresse, tlsCfg)
	} else {
		conn, err = d.Dial("tcp", adresse)
	}
	if err != nil {
		return nil, fmt.Errorf("serveur %s injoignable : %w", adresse, err)
	}
	_ = conn.SetDeadline(time.Now().Add(2 * delaiSMTP))
	c, err := smtp.NewClient(conn, r.Hote)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("serveur %s : %w", adresse, err)
	}
	if err := c.Hello(nomMachineSMTP(r.Expediteur)); err != nil {
		c.Close()
		return nil, err
	}
	_, chiffre := conn.(*tls.Conn)
	if !chiffre {
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(tlsCfg); err != nil {
				c.Close()
				return nil, fmt.Errorf("chiffrement (STARTTLS) refusé : %w", err)
			}
			chiffre = true
		}
	}
	if r.Utilisateur != "" {
		if !chiffre && !hoteLocal(r.Hote) {
			c.Close()
			return nil, errors.New("le serveur ne propose pas de chiffrement : mot de passe non envoyé (port 465 ou 587 attendu)")
		}
		if err := c.Auth(identificationSMTP{r.Utilisateur, r.MotDePasse}); err != nil {
			c.Close()
			return nil, fmt.Errorf("identification refusée : %w", errIdentificationSMTP{err})
		}
	}
	return c, nil
}

// errIdentificationSMTP : utilisateur ou mot de passe refusé par le serveur.
type errIdentificationSMTP struct{ err error }

func (e errIdentificationSMTP) Error() string { return e.err.Error() }
func (e errIdentificationSMTP) Unwrap() error { return e.err }

// identificationSMTP : AUTH PLAIN, envoyée seulement sur une connexion
// chiffrée (vérifié par ouvrirSMTP ; serveur local admis pour les essais).
type identificationSMTP struct{ utilisateur, motDePasse string }

func (i identificationSMTP) Start(*smtp.ServerInfo) (string, []byte, error) {
	return "PLAIN", []byte("\x00" + i.utilisateur + "\x00" + i.motDePasse), nil
}

func (i identificationSMTP) Next(_ []byte, plus bool) ([]byte, error) {
	if plus {
		return nil, errors.New("réponse inattendue du serveur")
	}
	return nil, nil
}

func hoteLocal(h string) bool {
	return h == "localhost" || h == "127.0.0.1" || h == "::1"
}

// nomMachineSMTP : nom donné au serveur (EHLO) : domaine de l'expéditeur.
func nomMachineSMTP(expediteur string) string {
	if i := strings.LastIndex(expediteur, "@"); i >= 0 && i < len(expediteur)-1 {
		return expediteur[i+1:]
	}
	return "localhost"
}

// verifierSMTP : connexion, chiffrement et identification, puis QUIT.
func verifierSMTP(r reglageSMTP) error {
	c, err := ouvrirSMTP(r)
	if err != nil {
		return err
	}
	return c.Quit()
}

// envoyerSMTP : un e-mail (utf-8), texte brut et HTML ; html vide : HTML
// fabriqué depuis le texte ; copie : adresses en copie (Cc), qui reçoivent
// aussi les réponses (Reply-To).
func envoyerSMTP(r reglageSMTP, a string, copie []string, sujet, texte, html, desab string) error {
	if r.Hote == "" {
		return errors.New("serveur d'envoi des e-mails non réglé (NAUTILINK_SMTP_HOTE ou espace administrateur)")
	}
	for _, x := range append([]string{a}, copie...) {
		if strings.ContainsAny(x, "\r\n<>,") || !strings.Contains(x, "@") {
			return fmt.Errorf("adresse invalide : %q", x)
		}
	}
	if strings.ContainsAny(r.Expediteur, "\r\n<>") || !strings.Contains(r.Expediteur, "@") {
		return fmt.Errorf("expéditeur invalide : %q", r.Expediteur)
	}
	c, err := ouvrirSMTP(r)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Mail(r.Expediteur); err != nil {
		return err
	}
	for _, x := range append([]string{a}, copie...) {
		if err := c.Rcpt(x); err != nil {
			return err
		}
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write([]byte(messageMail(r.Expediteur, a, copie, sujet, texte, html, desab))); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// messageMail : e-mail du serveur (D-215, TODO-4.29) : texte brut, toujours
// joint, et version HTML avec le logo NautiLink en image jointe au message
// (cid, sans téléchargement d'image externe), chacune avec le pied de page
// et le lien vers le site (mail_html.go, RG-NOT-10) ; html vide : HTML
// fabriqué depuis le texte ; copie : en-têtes Cc et Reply-To ; desab : lien
// « Se désabonner », en-têtes List-Unsubscribe et List-Unsubscribe-Post.
func messageMail(de, a string, copie []string, sujet, texte, html, desab string) string {
	if html == "" {
		html = htmlMail(texte)
	}
	id := make([]byte, 12)
	_, _ = rand.Read(id)
	alt, rel := frontiereMail(), frontiereMail()
	var m strings.Builder
	m.WriteString("From: NautiLink <" + de + ">\r\n" +
		"To: " + a + "\r\n")
	if len(copie) > 0 {
		m.WriteString("Cc: " + strings.Join(copie, ", ") + "\r\n" +
			"Reply-To: " + strings.Join(copie, ", ") + "\r\n")
	}
	if desab != "" && !strings.ContainsAny(desab, "\r\n<>") { // RG-NOT-12, RFC 8058
		m.WriteString("List-Unsubscribe: <" + desab + ">\r\n" +
			"List-Unsubscribe-Post: List-Unsubscribe=One-Click\r\n")
	}
	m.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", sujet) + "\r\n" +
		"Date: " + time.Now().Format(time.RFC1123Z) + "\r\n" +
		"Message-ID: <" + hex.EncodeToString(id) + "@" + nomMachineSMTP(de) + ">\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: multipart/alternative; boundary=\"" + alt + "\"\r\n\r\n")
	m.WriteString("--" + alt + "\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
	m.WriteString(enQuotedPrintable(texte + piedMailTexte))
	m.WriteString("\r\n--" + alt + "\r\nContent-Type: multipart/related; boundary=\"" + rel + "\"; type=\"text/html\"\r\n\r\n")
	m.WriteString("--" + rel + "\r\nContent-Type: text/html; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
	m.WriteString(enQuotedPrintable(html))
	m.WriteString("\r\n--" + rel + "\r\nContent-Type: image/png; name=\"logo-nautilink.png\"\r\n" +
		"Content-Transfer-Encoding: base64\r\nContent-ID: <" + cidLogo + ">\r\n" +
		"Content-Disposition: inline; filename=\"logo-nautilink.png\"\r\n\r\n")
	b := base64.StdEncoding.EncodeToString(logoMail())
	for len(b) > 76 {
		m.WriteString(b[:76] + "\r\n")
		b = b[76:]
	}
	m.WriteString(b + "\r\n--" + rel + "--\r\n--" + alt + "--\r\n")
	return m.String()
}

// domaineEmail : partie après « @ », seule écrite dans les journaux
// techniques (pas l'adresse entière).
func domaineEmail(adresse string) string {
	if i := strings.LastIndex(adresse, "@"); i >= 0 {
		return adresse[i+1:]
	}
	return "?"
}
