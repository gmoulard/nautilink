package main

import "testing"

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
