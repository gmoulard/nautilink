package main

import (
	"strings"
	"testing"
)

// TODO-6.74 : une position automatique sur une seule ligne, heure, lieu,
// position ; le nom du lieu seul dans Lieu.
func TestJournalPositionAutomatiqueUneLigne(t *testing.T) {
	nom := "Port Marchand"
	evts := []evenementJSON{
		{Type: "position_automatique", Lieu: &nom, Position: &positionJSON{Latitude: 43.1133, Longitude: 5.9317}},
		{Type: "position_automatique", Position: &positionJSON{Latitude: 43.1, Longitude: 5.9}},
		{Type: "position_manuelle", Lieu: &nom, Position: &positionJSON{Latitude: 43.1, Longitude: 5.9}},
	}
	l := journalPresente(evts, nil, false)
	if !l[0].Auto || l[0].Lieu != nom || l[0].Coordonnees != coordonnees(*evts[0].Position) {
		t.Fatalf("auto avec lieu : %+v", l[0])
	}
	if !l[1].Auto || l[1].Lieu != "" || l[1].Coordonnees == "" {
		t.Fatalf("auto sans lieu : %+v", l[1])
	}
	if l[2].Auto || l[2].Lieu != nom {
		t.Fatalf("manuelle : %+v", l[2])
	}
}

// D-448, RG-JRN-13 : position automatique cachée quand seuls l'heure et la
// position changent depuis l'entrée affichée juste avant ; affichée quand le
// nom du lieu le plus proche change ; les autres entrées restent.
func TestJournalPositionsRepetees(t *testing.T) {
	a, b := "Port Marchand", "Porquerolles"
	pos := &positionJSON{Latitude: 43.1, Longitude: 5.9}
	evts := []evenementJSON{
		{ID: "1", Type: "position_automatique", Lieu: &a, Position: pos},
		{ID: "2", Type: "position_automatique", Lieu: &a, Position: pos},
		{ID: "3", Type: "position_automatique", Lieu: &b, Position: pos},
		{ID: "4", Type: "note"},
		{ID: "5", Type: "position_automatique", Lieu: &b, Position: pos},
		{ID: "6", Type: "position_automatique", Lieu: &b, Position: pos},
		{ID: "7", Type: "position_automatique", Position: pos},
		{ID: "8", Type: "position_automatique", Position: pos},
	}
	var ids []string
	for _, l := range journalPresente(evts, nil, false) {
		ids = append(ids, l.E.ID)
	}
	if got := strings.Join(ids, ","); got != "1,3,4,5,7" {
		t.Fatalf("lignes : %s", got)
	}
}
