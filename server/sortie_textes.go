package main

import (
	"fmt"
	"strings"
)

// Textes des sorties de Roadlink (API commune, A4 et A5) : alerte sans
// position et SOS à terre, sans mot de la mer (RG-VEI-05, RG-SOS-03 de
// Roadlink ; conduite à tenir validée par l'utilisateur, D-49 de Roadlink).

// sortie : l'alerte ou la navigation est une sortie de Roadlink.
func (d donneesSos) sortie() bool { return d.bateau.Application == appFilDeRoute }

// marque : nom de l'application en tête des SMS.
func (d donneesSos) marque() string {
	if d.sortie() {
		return "Roadlink"
	}
	return "NautiLink"
}

// procedure : conduite à tenir des amis : celle de la mer (procedureSos),
// ou celle d'une sortie à terre.
func (d donneesSos) procedure(l string) string {
	if !d.sortie() {
		return procedureSos(l, d.navigateur, d.telNav)
	}
	return procedureSortie(l, d.navigateur, d.telNav)
}

// procedureSortie : conduite à tenir aux amis après un SOS ou une alerte
// d'une sortie (« Aux amis » de textes/conduite-apres-sos.md de Roadlink).
func procedureSortie(l, voyageur, telephone string) string {
	telephone = strings.TrimSpace(telephone)
	appel := enLangue(l, "Appelez "+voyageur+".", "Call "+voyageur+".", "Llame a "+voyageur+".", "Chiami "+voyageur+".", "Rufen Sie "+voyageur+" an.")
	if telephone != "" {
		appel = enLangue(l, "Appelez "+voyageur+" au "+telephone+".", "Call "+voyageur+" on "+telephone+".", "Llame a "+voyageur+" al "+telephone+".", "Chiami "+voyageur+" al "+telephone+".", "Rufen Sie "+voyageur+" unter "+telephone+" an.")
	}
	return appel + " " + enLangue(l,
		"Sans réponse, appelez le 112 et donnez la position ci-dessous, ce qui se passe et le nombre de personnes concernées. Depuis un autre pays que celui de "+voyageur+", dites aux secours dans quel pays se trouve la position.",
		"If there is no answer, call 112 and give the position below, what is happening and the number of people involved. From another country than "+voyageur+"'s, tell the rescue services which country the position is in.",
		"Si no responde, llame al 112 e indique la posición siguiente, lo que ocurre y el número de personas afectadas. Desde otro país que el de "+voyageur+", diga a los servicios de emergencia en qué país está la posición.",
		"Senza risposta, chiami il 112 e indichi la posizione qui sotto, cosa succede e il numero di persone coinvolte. Da un paese diverso da quello di "+voyageur+", dica ai soccorsi in quale paese si trova la posizione.",
		"Ohne Antwort rufen Sie die 112 an und nennen die Position unten, was passiert und die Zahl der betroffenen Personen. Aus einem anderen Land als dem von "+voyageur+" sagen Sie den Rettungskräften, in welchem Land die Position liegt.")
}

// champs : tableau des e-mails : celui du bateau, ou pour une sortie le
// type de sortie, le téléphone du voyageur et la position.
func (d donneesSos) champs(l string, personnes *int, pos *positionMail, nomPosition string) []champMail {
	if !d.sortie() {
		return champsBateau(l, d.bateau, personnes, d.chef, pos, nomPosition, d.decalage)
	}
	var c []champMail
	ajout := func(nom, v string) {
		if strings.TrimSpace(v) != "" {
			c = append(c, champMail{nom: nom, valeur: v})
		}
	}
	ajout(enLangue(l, "Type de sortie", "Outing type", "Tipo de salida", "Tipo di uscita", "Art des Ausflugs"), d.bateau.Nom)
	ajout(enLangue(l, "Téléphone", "Phone", "Teléfono", "Telefono", "Telefon"), d.telNav)
	if pos != nil {
		if nomPosition == "" {
			nomPosition = enLangue(l, "Dernière position", "Last position")
		}
		v := fmt.Sprintf("%.5f, %.5f", pos.lat, pos.lon) + " (" + heureEnvoyee(pos.heure, d.decalage, true) + ")" + suffixeChoisie(l, pos.choisie)
		c = append(c, champMail{nom: nomPosition, valeur: v, lien: fmt.Sprintf("https://www.google.com/maps?q=%.5f,%.5f", pos.lat, pos.lon)})
	}
	return c
}

// titreRetard : fin du titre de l'alerte sans position : « PAN PAN PAN »
// en mer ; pour une sortie, pas de mot de la mer ni « SOS » (RG-VEI-05).
func (d donneesSos) titreRetard(l string) string {
	if d.sortie() && d.sansReponse {
		return enLangue(l, "NE RÉPOND PAS", "NOT ANSWERING", "NO RESPONDE", "NON RISPONDE", "ANTWORTET NICHT")
	}
	if d.sortie() {
		return enLangue(l, "AUCUNE POSITION", "NO POSITION", "SIN POSICIÓN", "NESSUNA POSIZIONE", "KEINE POSITION")
	}
	return "PAN PAN PAN"
}

// sansReseau : phrase de l'alerte sans position d'une sortie (RG-VEI-05).
func sansReseau(l string) string {
	return enLangue(l, "C'est fréquent dans une zone sans réseau.", "This is common in an area without mobile coverage.", "Es frecuente en una zona sin cobertura.", "È frequente in una zona senza copertura.", "Das kommt in Gebieten ohne Netz häufig vor.")
}

// texteSmsSosSortie : SMS SOS d'une sortie (RG-SOS-03 de Roadlink) : nom
// et téléphone du voyageur, type de sortie, problème, position avec son
// heure et lien de carte, conduite à tenir, lien de suivi.
func texteSmsSosSortie(d donneesSos, adresse string) string {
	l, al := d.lng, d.al
	t := []string{"SOS Roadlink " + d.navigateur + ", " + d.bateau.Nom + "."}
	if p := al.ProblemeRencontre; p != nil && strings.TrimSpace(*p) != "" {
		t = append(t, enLangue(l, "Problème : ", "Problem: ")+strings.TrimSpace(*p)+".")
	}
	if p := al.Position; p != nil {
		t = append(t, enLangue(l, "Position ", "Position ")+coordonneesDans(l, *p)+enLangue(l, " à ", " at ")+
			heureEnvoyee(p.HeureAcquisition, d.decalage, true)+" : "+lienCarteSms(p.Latitude, p.Longitude))
	} else {
		t = append(t, enLangue(l, "GPS NON DISPONIBLE", "GPS UNAVAILABLE"))
	}
	t = append(t, d.procedure(l))
	if s := ligneSuivre(l, d.lien(adresse)); s != "" {
		t = append(t, s)
	}
	return strings.Join(t, "\n")
}

// texteNeRepondPas : première phrase de l'alerte « ne répond pas » (RG-VEI-05 de Roadlink).
func texteNeRepondPas(l, qui, heure string) string {
	return qui + enLangue(l, " ne répond pas depuis ", " is not answering since ", " no responde desde las ", " non risponde dalle ", " antwortet nicht seit ") + heure + "."
}

// texteFin : texte de la fin d'alerte ; pour une sortie, sans « retard » ni
// « navigation » (RG-VEI-06 de Roadlink).
func (d donneesSos) texteFin(l string, cause causeFinRetard, pos *derniereConnue, decalage *int, date bool) string {
	if !d.sortie() {
		return texteFinRetard(l, d.navigateur, cause, pos, decalage, date)
	}
	t := titreFinRetard(l) + enLangue(l, " : ", ": ")
	switch cause {
	case reponseRecue:
		return t + enLangue(l, "l'alerte est levée, "+d.navigateur+" a répondu.", "the alert is lifted, "+d.navigateur+" has answered.", "la alerta se ha levantado, "+d.navigateur+" ha respondido.", "l'allerta è revocata, "+d.navigateur+" ha risposto.", "der Alarm ist aufgehoben, "+d.navigateur+" hat geantwortet.")
	case navigationCloturee:
		return t + enLangue(l, "l'alerte est levée, la sortie est terminée.", "the alert is lifted, the outing has ended.", "la alerta se ha levantado, la salida ha terminado.", "l'allerta è revocata, l'uscita è terminata.", "der Alarm ist aufgehoben, der Ausflug ist beendet.")
	case navigationFinie:
		return t + enLangue(l, "l'alerte est levée, "+d.navigateur+" a terminé la sortie.", "the alert is lifted, "+d.navigateur+" has ended the outing.", "la alerta se ha levantado, "+d.navigateur+" ha terminado la salida.", "l'allerta è revocata, "+d.navigateur+" ha terminato l'uscita.", "der Alarm ist aufgehoben, "+d.navigateur+" hat den Ausflug beendet.")
	}
	t += enLangue(l, "l'alerte est levée, "+d.navigateur+" a de nouveau envoyé sa position", "the alert is lifted, "+d.navigateur+" has sent a position again", "la alerta se ha levantado, "+d.navigateur+" ha enviado de nuevo su posición", "l'allerta è revocata, "+d.navigateur+" ha inviato di nuovo la sua posizione", "der Alarm ist aufgehoben, "+d.navigateur+" hat wieder eine Position gesendet")
	if pos != nil {
		t += enLangue(l, " (position de ", " (position of ") + heureEnvoyee(pos.heure, decalage, date) + ")"
	}
	return t + "."
}
