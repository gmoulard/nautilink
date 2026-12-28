package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Température de l'eau de l'instrument « Météo » (RG-NAV-83, D-28dec26-08:47-216) : mesure HTMNET
// (ERDDAP de l'OSU Pytheas) d'un capteur proche et récente, sinon modèle
// d'Open-Meteo Marine, sinon rien. Chaque service est éteint tant que son
// adresse n'est pas réglée. Seuils réglables, non décidés
// (Q-28dec26-08:47-884) ; licence d'Open-Meteo à décider avant la production
// (Q-28dec26-08:47-121). Formats réels non vérifiés : essais sur faux services.

const (
	sourceEauHTMNET    = "HTMNET"
	sourceEauOpenMeteo = "Open-Meteo"

	delaiEau         = 4 * time.Second
	gardeEauHTMNET   = 10 * time.Minute
	gardeEauModele   = time.Hour
	gardeEauEchec    = time.Minute
	limiteEauReponse = 2 << 20
	maxPointsEau     = 1000
)

type temperatureEau struct {
	celsius float64
	source  string
	heure   time.Time // de la mesure ou du modèle
	lat     float64
	lon     float64
}

type eauGardee struct {
	mesures []temperatureEau
	jusqua  time.Time
}

type serviceEau struct {
	htmnetURL, openMeteoURL string
	distanceKm              float64
	age                     time.Duration
	delai                   time.Duration // par demande
	client                  *http.Client

	mu    sync.Mutex
	garde map[string]eauGardee
}

func nouveauServiceEau(cfg config) *serviceEau {
	return &serviceEau{
		htmnetURL: cfg.HTMNET, openMeteoURL: cfg.OpenMeteo,
		distanceKm: cfg.HTMNETDistanceKm,
		age:        time.Duration(cfg.HTMNETAgeHeures * float64(time.Hour)),
		delai:      delaiEau,
		client:     &http.Client{},
	}
}

// temperature : nil quand aucune source ne la donne.
func (s *serviceEau) temperature(ctx context.Context, lat, lon float64, maintenant time.Time) *temperatureEau {
	if s == nil {
		return nil
	}
	if s.htmnetURL != "" {
		var proche *temperatureEau
		var distance float64
		for _, m := range s.lire(ctx, "htmnet", s.htmnetURL, gardeEauHTMNET, maintenant, lireHTMNET) {
			d := distanceKmEau(lat, lon, m.lat, m.lon)
			age := maintenant.Sub(m.heure)
			if d > s.distanceKm || age > s.age || age < -time.Hour {
				continue
			}
			// Le capteur le plus proche, sa mesure la plus récente.
			if proche == nil || d < distance || (d == distance && m.heure.After(proche.heure)) {
				proche, distance = &m, d
			}
		}
		if proche != nil {
			return proche
		}
	}
	if s.openMeteoURL == "" {
		return nil
	}
	u, err := url.Parse(s.openMeteoURL)
	if err != nil {
		log.Print("température de l'eau : adresse d'Open-Meteo invalide")
		return nil
	}
	// Position arrondie à 0,05° (environ 5 km) : moins précise hors du
	// serveur, et un seul appel pour les bateaux voisins.
	arrondi := func(v float64) string { return fmt.Sprintf("%.2f", math.Round(v*20)/20) }
	q := u.Query()
	q.Set("latitude", arrondi(lat))
	q.Set("longitude", arrondi(lon))
	q.Set("current", "sea_surface_temperature")
	q.Set("timeformat", "unixtime")
	u.RawQuery = q.Encode()
	r := s.lire(ctx, "om "+arrondi(lat)+" "+arrondi(lon), u.String(), gardeEauModele, maintenant, lireOpenMeteo)
	if len(r) == 0 {
		return nil
	}
	return &r[0]
}

// lire : réponse gardée en mémoire, sinon demandée ; un échec est gardé une
// minute, sans mesure.
func (s *serviceEau) lire(ctx context.Context, cle, adresse string, duree time.Duration, maintenant time.Time, decoder func([]byte) ([]temperatureEau, error)) []temperatureEau {
	s.mu.Lock()
	e, ok := s.garde[cle]
	s.mu.Unlock()
	if ok && maintenant.Before(e.jusqua) {
		return e.mesures
	}
	mesures, err := s.demander(ctx, adresse, decoder)
	if err != nil {
		// Sans l'adresse : elle peut porter une clé et la position.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		service, _, _ := strings.Cut(cle, " ")
		log.Printf("température de l'eau, %s : %v", service, err)
		duree = gardeEauEchec
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.garde == nil || len(s.garde) >= maxPointsEau {
		s.garde = map[string]eauGardee{}
	}
	s.garde[cle] = eauGardee{mesures, maintenant.Add(duree)}
	return mesures
}

func (s *serviceEau) demander(ctx context.Context, adresse string, decoder func([]byte) ([]temperatureEau, error)) ([]temperatureEau, error) {
	// Un délai par demande, pour qu'HTMNET en panne laisse Open-Meteo
	// répondre ; détaché de l'appelant, dont l'abandon ne doit pas être gardé
	// comme un échec pour les autres.
	ctx, fin := context.WithTimeout(context.WithoutCancel(ctx), s.delai)
	defer fin()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, adresse, nil)
	if err != nil {
		return nil, err
	}
	rep, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer rep.Body.Close()
	if rep.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("réponse %d", rep.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(rep.Body, limiteEauReponse+1))
	if err != nil {
		return nil, err
	}
	if len(b) > limiteEauReponse {
		return nil, errors.New("réponse trop grosse")
	}
	return decoder(b)
}

// eauPlausible : hors de ces bornes, la valeur est une erreur de capteur.
func eauPlausible(c float64) bool { return c >= -3 && c <= 40 }

// lireHTMNET : table JSON d'un ERDDAP (tabledap), colonnes « time »,
// « latitude », « longitude » et une température en °C (nom contenant
// « temp », ou « sst »).
func lireHTMNET(b []byte) ([]temperatureEau, error) {
	var r struct {
		Table struct {
			ColumnNames []string `json:"columnNames"`
			Rows        [][]any  `json:"rows"`
		} `json:"table"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	iH, iLat, iLon, iT := -1, -1, -1, -1
	for i, n := range r.Table.ColumnNames {
		switch n = strings.ToLower(n); {
		case n == "time":
			iH = i
		case n == "latitude":
			iLat = i
		case n == "longitude":
			iLon = i
		case iT < 0 && (n == "sst" || strings.Contains(n, "temp") && !strings.Contains(n, "air") && !strings.HasSuffix(n, "_qc")):
			iT = i
		}
	}
	if iH < 0 || iLat < 0 || iLon < 0 || iT < 0 {
		return nil, errors.New("colonnes attendues absentes")
	}
	var mesures []temperatureEau
	for _, l := range r.Table.Rows {
		if len(l) != len(r.Table.ColumnNames) {
			continue
		}
		texte, _ := l[iH].(string)
		heure, err := time.Parse(time.RFC3339, texte)
		lat, ok1 := l[iLat].(float64)
		lon, ok2 := l[iLon].(float64)
		c, ok3 := l[iT].(float64)
		if err != nil || !ok1 || !ok2 || !ok3 || !eauPlausible(c) {
			continue
		}
		mesures = append(mesures, temperatureEau{c, sourceEauHTMNET, heure.UTC(), lat, lon})
	}
	return mesures, nil
}

// lireOpenMeteo : « current » de l'API Marine, heure en secondes Unix ; à
// terre, la valeur est nulle.
func lireOpenMeteo(b []byte) ([]temperatureEau, error) {
	var r struct {
		Current *struct {
			Time int64    `json:"time"`
			Eau  *float64 `json:"sea_surface_temperature"`
		} `json:"current"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	if r.Current == nil {
		return nil, errors.New("réponse sans « current »")
	}
	if r.Current.Eau == nil || r.Current.Time <= 0 || !eauPlausible(*r.Current.Eau) {
		return nil, nil
	}
	return []temperatureEau{{celsius: *r.Current.Eau, source: sourceEauOpenMeteo, heure: time.Unix(r.Current.Time, 0).UTC()}}, nil
}

// distanceKmEau : distance entre deux points, formule de haversine.
func distanceKmEau(lat1, lon1, lat2, lon2 float64) float64 {
	const rad = math.Pi / 180
	a := math.Pow(math.Sin((lat2-lat1)*rad/2), 2) +
		math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Pow(math.Sin((lon2-lon1)*rad/2), 2)
	return 2 * 6371 * math.Asin(math.Min(1, math.Sqrt(a)))
}
