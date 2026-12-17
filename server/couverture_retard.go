package main

import "time"

// seuilPositionEnRetard : une position reçue par le serveur plus de 10
// minutes après son acquisition est « arrivée en retard » (RG-NAV-59, D-380).
const seuilPositionEnRetard = 10 * time.Minute

// positionEnRetard : vrai pour un événement avec position reçu plus de
// seuilPositionEnRetard après son acquisition.
func positionEnRetard(avecPosition bool, acquisition, recu time.Time) bool {
	return avecPosition && recu.Sub(acquisition) > seuilPositionEnRetard
}
