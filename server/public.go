package main

import (
	"context"
	"net/http"
	"strconv"
	"time"
)

// Lien public d'une navigation (RG-PAR-15, D-233) : une adresse secrète
// propre à chaque navigation, /public/<jeton>, ouvre sa page en lecture
// seule sans compte, comme un ami la voit, sans la liste des amis ni les
// coordonnées du navigateur. Le jeton (256 bits) est créé au démarrage si le
// réglage du compte « Lien public pour mes nouvelles navigations » est coché ;
// son navigateur le désactive ou en crée un nouveau depuis la page de la
// navigation. Valable pendant la navigation et trois mois après sa fin, hors
// corbeille.

// moisLienPublic : validité du lien après la fin de la navigation.
const moisLienPublic = 3

// finLienPublic : fin de validité du lien d'une navigation terminée ; nulle
// pendant la navigation.
func finLienPublic(n navLigne) *time.Time {
	if n.finEnr == nil {
		return nil
	}
	f := n.finEnr.AddDate(0, moisLienPublic, 0)
	return &f
}

// lienPublicValide : le lien ouvre encore la page.
func lienPublicValide(n navLigne, maintenant time.Time) bool {
	if n.jetonPublic == nil || n.supprimee != nil {
		return false
	}
	f := finLienPublic(n)
	return f == nil || maintenant.Before(*f)
}

func errLienPublic() error {
	return &erreurAPI{http.StatusNotFound, "lien_public_invalide",
		"Ce lien n'ouvre plus cette navigation : il a été désactivé, la navigation est terminée depuis plus de trois mois, ou elle a été supprimée.", 0}
}

// navigationPublique : navigation du jeton, si son lien est valable.
func (a *app) navigationPublique(ctx context.Context, jeton string) (navLigne, error) {
	if len(jeton) < 32 || len(jeton) > 128 {
		return navLigne{}, errLienPublic()
	}
	n, err := lireNav(a.b.pool.QueryRow(ctx, "SELECT "+colonnesNav+" FROM navigations WHERE jeton_public_empreinte = $1", empreinte(jeton)))
	if err != nil || !lienPublicValide(n, a.maintenant()) {
		return n, errLienPublic()
	}
	return n, nil
}

// lienPublicValable : lien public de [n] pour les e-mails aux amis
// (RG-PAR-15) ; vide sans lien valable ou sans adresse publique.
func (a *app) lienPublicValable(n navLigne) string {
	if a.cfg.AdressePublique == "" || !lienPublicValide(n, a.maintenant()) {
		return ""
	}
	return a.cfg.AdressePublique + "/public/" + *n.jetonPublic
}

// changerLienPublic : son navigateur désactive le lien ou en crée un
// nouveau, qui remplace l'ancien (RG-PAR-15).
func (a *app) changerLienPublic(ctx context.Context, utilisateur, id string, actif bool) error {
	n, err := a.navigationDuNavigateur(ctx, utilisateur, id)
	if err != nil {
		return err
	}
	if n.supprimee != nil {
		return errInterdit("corbeille", "Cette navigation est dans la corbeille.")
	}
	var jeton *string
	var emp []byte
	if actif {
		j := nouveauJeton()
		emp = empreinte(j)
		j = chiffrer(j) // D-437
		jeton = &j
	}
	_, err = a.b.pool.Exec(ctx, "UPDATE navigations SET jeton_public = $2, jeton_public_empreinte = $3 WHERE id = $1", n.id, jeton, emp)
	return err
}

func init() {
	messages["lien_cree"] = "Nouveau lien public créé : l'ancien n'ouvre plus la navigation."
	messages["lien_desactive"] = "Lien public désactivé."
}

func (a *app) routesWebPublic(mux *http.ServeMux, c string) {
	p := c + "/public/{jeton}"
	page := func(w http.ResponseWriter, r *http.Request, d *donneesPage, h formatHeure, l string) (navLigne, donneesNavigation, error) {
		n, err := a.navigationPublique(r.Context(), r.PathValue("jeton"))
		if err != nil {
			return n, donneesNavigation{}, err
		}
		nav, err := a.donneesVues(r.Context(), n, "public", "", h, l)
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		origineSeulement(w)
		return n, nav, err
	}
	mux.HandleFunc("GET "+p, a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		_, nav, err := page(w, r, d, heureWeb, d.langue())
		if err != nil {
			return err
		}
		d.Titre, d.D = nav.N.Nom, nav
		d.Rubrique = ""
		a.rendre(w, "navigation.html", d)
		return nil
	}))
	mux.HandleFunc("GET "+p+"/direct", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		n, err := a.navigationPublique(r.Context(), r.PathValue("jeton"))
		if err != nil {
			return err
		}
		q := r.URL.Query()
		depuis, _ := strconv.ParseInt(q.Get("depuis"), 10, 64)
		evts, supprimes, curseur, err := a.journalDeBord(r.Context(), n, depuis)
		if err != nil {
			return err
		}
		if n.enCours() && len(evts) == 0 && len(supprimes) == 0 && q.Get("version") == strconv.Itoa(n.version) {
			w.Header().Set("X-Etat", "en_cours")
			w.Header().Set("X-Curseur", strconv.FormatInt(curseur, 10))
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusNoContent)
			return nil
		}
		_, nav, err := page(w, r, d, heureWeb, d.langue())
		if err != nil {
			return err
		}
		d.D = nav
		w.Header().Set("X-Etat", nav.N.Etat)
		w.Header().Set("X-Curseur", strconv.FormatInt(nav.Curseur, 10))
		w.Header().Set("X-Version", strconv.Itoa(nav.N.Version))
		a.rendre(w, "navigation-direct", d)
		return nil
	}))
	// Photos et notes vocales du journal de la navigation.
	mux.HandleFunc("GET "+p+"/fichiers/{evenement}", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		n, err := a.navigationPublique(r.Context(), r.PathValue("jeton"))
		if err != nil {
			return err
		}
		id := r.PathValue("evenement")
		if !estUUID(id) {
			return errIntrouvable()
		}
		var typ string
		var contenu []byte
		if err := a.b.pool.QueryRow(r.Context(), `SELECT f.type_media, f.contenu FROM fichiers f JOIN evenements e ON e.id = f.evenement_id
			WHERE f.evenement_id = $1 AND e.navigation_id = $2 AND e.supprime_le IS NULL`, id, n.id).Scan(&typ, &contenu); err != nil {
			return errIntrouvable()
		}
		w.Header().Set("Content-Type", typ)
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Set("Content-Length", strconv.Itoa(len(contenu)))
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		_, _ = w.Write(contenu)
		return nil
	}))
	// Photo du bateau de la navigation.
	mux.HandleFunc("GET "+p+"/bateau/photo", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		n, err := a.navigationPublique(r.Context(), r.PathValue("jeton"))
		if err != nil {
			return err
		}
		return a.ecrirePhotoBateau(w, r, n.bateau)
	}))
	// Exports, comme pour un ami (RG-NAV-19, RG-WEB-09), sans les amis.
	exporter := func(extension, typeMedia string, produire func(context.Context, donneesNavigation) ([]byte, error)) {
		mux.HandleFunc("GET "+p+"/"+extension, a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
			_, nav, err := page(w, r, d, heureWeb, "fr")
			if err != nil {
				return err
			}
			doc, err := produire(r.Context(), nav)
			if err != nil {
				return err
			}
			envoyerExport(w, nav, extension, typeMedia, doc)
			return nil
		}))
	}
	exporter("csv", "text/csv; charset=utf-8", a.produireCSV)
	exporter("yaml", "application/yaml; charset=utf-8", a.produireYAML)
	exporter("gpx", "application/gpx+xml; charset=utf-8", a.produireGPX)
	mux.HandleFunc("GET "+p+"/pdf", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		n, nav, err := page(w, r, d, heurePDF, "fr")
		if err != nil {
			return err
		}
		doc, err := a.pdfDe(r.Context(), n, nav)
		if err != nil {
			return err
		}
		envoyerExport(w, nav, "pdf", "application/pdf", doc)
		return nil
	}))
	// Désactiver ou recréer le lien : son navigateur seulement.
	mux.HandleFunc("POST "+c+"/navigations/{id}/lien-public", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		actif := r.FormValue("action") == "creer"
		if err := a.changerLienPublic(r.Context(), s.utilisateur, r.PathValue("id"), actif); err != nil {
			return err
		}
		ok := "lien_desactive"
		if actif {
			ok = "lien_cree"
		}
		// Depuis la page « Modification » (navigation en cours, D-261) : retour
		// sur elle.
		page := c + "/navigations/" + r.PathValue("id")
		if r.FormValue("retour") == "modification" {
			page += "/modification"
		}
		http.Redirect(w, r, page+"?ok="+ok+"#lien-public", http.StatusSeeOther)
		return nil
	}))
}
