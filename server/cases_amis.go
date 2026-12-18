package main

import "slices"

// caseAmiJSON : cases d'un ami à l'écran de démarrage (RG-NAV-25, D-298),
// gardées par le serveur avec la navigation : « E-mail » et « SMS »
// choisissent le canal des messages de la navigation ; le SOS part à tous
// les amis par tous les canaux connus, et aucun ami ne reçoit les positions
// automatiques (le serveur n'en envoie l'e-mail qu'au navigateur,
// RG-NOT-06 ; les SMS partent du téléphone Android, qui lit ces cases).
type caseAmiJSON struct {
	ContactID string `json:"contactId"`
	// AlerteSeulement : ancienne case « Alerte seulement » (D-210),
	// supprimée par D-298 ; toujours vraie, quelle que soit la valeur reçue,
	// pour les applications d'avant D-298 qui la lisent encore.
	AlerteSeulement *bool `json:"alerteSeulement"`
	// Email : absente, celle de personnesAlertees (cochée sans liste).
	Email *bool `json:"email"`
	// Sms : nulle quand le support ne l'affiche pas (ami sans numéro,
	// ancienne Application web) ; cochée par défaut (RG-NAV-25, D-411).
	Sms *bool `json:"sms"`
}

// normaliserCases : cases complétées (« E-mail » cochée par défaut,
// « alerteSeulement » toujours vraie, D-298) ; sans liste personnesAlertees, celle des amis cochés
// « E-mail ».
func (d *demarrageJSON) normaliserCases() error {
	if d.CasesAmis == nil {
		return nil
	}
	vrai := true
	cases := []caseAmiJSON{}
	vus := map[string]bool{}
	for _, c := range *d.CasesAmis {
		if !estUUID(c.ContactID) {
			return errInvalide("Personne alertée invalide.")
		}
		if vus[c.ContactID] {
			continue
		}
		vus[c.ContactID] = true
		c.AlerteSeulement = &vrai
		if c.Email == nil {
			e := d.PersonnesAlertees == nil || slices.Contains(*d.PersonnesAlertees, c.ContactID)
			c.Email = &e
		}
		cases = append(cases, c)
	}
	d.CasesAmis = &cases
	if d.PersonnesAlertees == nil {
		alertees := []string{}
		for _, c := range cases {
			if *c.Email {
				alertees = append(alertees, c.ContactID)
			}
		}
		d.PersonnesAlertees = &alertees
	}
	return nil
}
