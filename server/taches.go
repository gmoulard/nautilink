package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// tachesDeFond : traitements faits par le serveur seul (x-traitements de
// docs/api/openapi.yaml), chaque minute :
// relance des e-mails SOS en échec (TODO-4.7, RG-SOS-18), purge de la
// corbeille (TODO-4.8), météo du départ et de l'arrivée (TODO-4.10), vent
// de chaque position automatique (TODO-4.54, RG-NAV-55), purge
// du journal des actions de l'espace administrateur (TODO-7.3), consommation
// du système (TODO-7.4), effacement des photos et des notes vocales quand
// le disque se remplit (D-367), mise à jour automatique (D-292), SMS envoyés par
// le serveur quand le téléphone ne l'a pas fait (D-313) ; et
// noms des lieux par Nominatim.
func (a *app) tachesDeFond(ctx context.Context) {
	if a.cfg.Nominatim != "" {
		go a.nommerLesLieux(ctx)
	}
	go a.proposerSitesMeteo(ctx)
	minute := time.NewTicker(time.Minute)
	defer minute.Stop()
	for {
		select {
		case <-ctx.Done():
			// Hits encore en mémoire écrits avant l'arrêt (RG-ADM-12).
			fin, annuler := context.WithTimeout(context.Background(), 5*time.Second)
			defer annuler()
			if a.b.prete() {
				_ = a.enregistrerHits(fin)
			}
			return
		case <-minute.C:
		}
		a.couv.relire() // nouveau trimestre des grilles de couverture
		if !a.b.prete() {
			continue
		}
		lourd := a.serveurCharge()
		for i, t := range a.tachesMinute() {
			if lourd && tacheDifferable(i) {
				continue
			}
			if err := t(ctx); err != nil && !estNavigationSupprimee(err) {
				log.Printf("tâche de fond : %v", err)
			}
		}
	}
}

// tachesMinute : tâches jouées chaque minute, dans cet ordre.
func (a *app) tachesMinute() []func(context.Context) error {
	return []func(context.Context) error{a.purgerLaCorbeille, a.relancerEmailsSos, a.relancerEmails, a.alertesDeRetard, a.navigationsLongues, a.smsDuServeur, a.relevesMeteo, a.ventsDesPositions, a.meteoTerreDesPositions, a.meteoDuJournal, a.purgerJournalAdmin, a.mesurerSysteme, a.effacerMedias, a.enregistrerHits, a.purgerActivite, a.purgeHoraireComptesParDefaut, a.miseAJourAuto, a.recompterTrous, a.purgerDalles}
}

// purgerDalles : dalles du fond de carte inutilisées depuis 30 jours
// effacées, une fois par heure (D-424).
func (a *app) purgerDalles(ctx context.Context) error {
	now := a.maintenant()
	if now.Minute() != 0 {
		return nil
	}
	return a.dalles.purger(ctx, now)
}

// ------------------------------------------------------------------ lieux

// Géocodage inverse (RG-NAV-16, RG-JRN-10) par Nominatim d'OpenStreetMap,
// avec un cache des noms (D-96) : positions arrondies au millième de degré
// (environ 100 mètres), une requête par seconde au plus (règle d'usage de
// Nominatim). Sans nom trouvé, les coordonnées en tiennent lieu.

var verrouNominatim sync.Mutex

func cleLieu(lat, lon float64) (int, int) {
	return int(math.Round(lat * 1000)), int(math.Round(lon * 1000))
}

func (a *app) nommerLesLieux(ctx context.Context) {
	client := &http.Client{Timeout: 10 * time.Second}
	for {
		if a.b.prete() {
			if n, err := a.nommerUnLot(ctx, client); err != nil {
				log.Printf("noms de lieux : %v", err)
			} else if n > 0 {
				continue
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(15 * time.Second):
		}
	}
}

// nommerUnLot : nomme jusqu'à 20 positions sans nom ; rend leur nombre.
func (a *app) nommerUnLot(ctx context.Context, client *http.Client) (int, error) {
	lignes, err := a.b.pool.Query(ctx, `SELECT id, latitude, longitude FROM evenements
		WHERE latitude IS NOT NULL AND NOT lieu_cherche ORDER BY recu_le LIMIT 20`)
	if err != nil {
		return 0, err
	}
	type aNommer struct {
		id       string
		lat, lon float64
	}
	var liste []aNommer
	for lignes.Next() {
		var x aNommer
		if err := lignes.Scan(&x.id, &x.lat, &x.lon); err != nil {
			lignes.Close()
			return 0, err
		}
		liste = append(liste, x)
	}
	lignes.Close()
	for _, x := range liste {
		nom, err := a.nomDuLieu(ctx, client, x.lat, x.lon)
		if err != nil {
			return 0, err // réessayé au tour suivant
		}
		if _, err := a.b.pool.Exec(ctx, `UPDATE evenements SET lieu = $2, lieu_cherche = true,
			modification = nextval('modifications') WHERE id = $1`, x.id, nom); err != nil {
			return 0, err
		}
	}
	return len(liste), nil
}

func (a *app) nomDuLieu(ctx context.Context, client *http.Client, lat, lon float64) (*string, error) {
	la, lo := cleLieu(lat, lon)
	var nom *string
	if err := a.b.pool.QueryRow(ctx, "SELECT nom FROM lieux WHERE latitude = $1 AND longitude = $2", la, lo).Scan(&nom); err == nil {
		return nom, nil
	}
	// Une requête par seconde au plus, tâche de fond et choix de la
	// destination sur une carte (D-331) confondus.
	verrouNominatim.Lock()
	defer verrouNominatim.Unlock()
	time.Sleep(time.Second)
	q := url.Values{"format": {"jsonv2"}, "lat": {fmt.Sprintf("%.3f", float64(la)/1000)},
		"lon": {fmt.Sprintf("%.3f", float64(lo)/1000)}, "zoom": {"14"}, "accept-language": {"fr"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.cfg.Nominatim+"/reverse?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "NautiLink/"+version)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Nominatim : %s", resp.Status)
	}
	var r struct {
		Name        string `json:"name"`
		DisplayName string `json:"display_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	if t := strings.TrimSpace(r.Name); t != "" {
		nom = &t
	} else if t, _, _ := strings.Cut(r.DisplayName, ","); strings.TrimSpace(t) != "" {
		t = strings.TrimSpace(t)
		nom = &t
	}
	_, err = a.b.pool.Exec(ctx, "INSERT INTO lieux (latitude, longitude, nom) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING", la, lo, nom)
	return nom, err
}

// serveurCharge : la file d'attente de l'entrée est chargée (TODO-4.88) ; les
// tâches différables sautent alors un tour, au plus 5 minutes de suite.
func (a *app) serveurCharge() bool {
	if a.charge == nil {
		return false
	}
	a.charge.mu.Lock()
	chargee := a.charge.attendent() > 0 || a.charge.enCours >= chargeSimultanees*3/4
	a.charge.mu.Unlock()
	if !chargee {
		a.toursSautes = 0
		return false
	}
	if a.toursSautes >= 5 {
		a.toursSautes = 0
		return false
	}
	a.toursSautes++
	return true
}

// tacheDifferable : rang (dans tachesMinute) des tâches non urgentes :
// corbeille, météo, vent des positions, journal météo, purges, système,
// trous de réseau, dalles. Les e-mails et SMS SOS, retards, navigations
// longues, mise à jour et
// effacement des médias (disque) ne sont jamais différés.
func tacheDifferable(i int) bool {
	switch i {
	case 0, 6, 7, 8, 9, 10, 13, 14, 16, 17:
		return true
	}
	return false
}
