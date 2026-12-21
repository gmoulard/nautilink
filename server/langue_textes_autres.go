package main

// Catalogues espagnol, italien et allemand (D-356, TODO-6.55) : texte
// français → texte traduit, pour enLangue (e-mails, notifications, SMS) et
// traduire() (pages de l'Application web). Un texte absent est pris dans le
// catalogue anglais (langue_textes.go). Vocabulaire : « navegación »,
// « navigazione », « Törn » (navigation) ; « amigo », « amico », « Freund »
// (ami) ; « cuaderno de bitácora », « giornale di bordo », « Logbuch »
// (journal de bord). Les textes de sécurité (SOS, alerte de retard,
// incident) sont à relire par une personne de chaque langue (TODO-6.55).

// traduction : un texte français et ses traductions.
type traduction struct{ fr, es, it, de string }

var textesAutres = []traduction{
	// « Vitesse & cap » du Web (D-368, TODO-6.93)
	{"Cap des 10 dernières minutes", "Rumbo de los últimos 10 minutos", "Rotta degli ultimi 10 minuti", "Kurs der letzten 10 Minuten"},
	// Page d'attente du serveur chargé (TODO-6.98, D-456)
	{"Serveur très chargé", "Servidor muy ocupado", "Server molto carico", "Server stark ausgelastet"},
	{"Serveur très chargé, nouvel essai dans %d secondes.", "Servidor muy ocupado, nuevo intento en %d segundos.", "Server molto carico, nuovo tentativo tra %d secondi.", "Server stark ausgelastet, neuer Versuch in %d Sekunden."},
	{"Votre envoi n'est pas parti : revenez à la page et renvoyez-le dans quelques secondes.", "Su envío no salió: vuelva a la página y envíelo de nuevo en unos segundos.", "Il tuo invio non è partito: torna alla pagina e invialo di nuovo tra qualche secondo.", "Ihre Eingabe wurde nicht gesendet: Gehen Sie zur Seite zurück und senden Sie sie in einigen Sekunden erneut."},
	{"Revenir à la page", "Volver a la página", "Torna alla pagina", "Zurück zur Seite"},
	{"Réessayer maintenant", "Reintentar ahora", "Riprova ora", "Jetzt erneut versuchen"},
	// Heure réelle de la fin après la proposition de terminer (D-454)
	{"À quelle heure la navigation s'est-elle réellement terminée ?", "¿A qué hora terminó realmente la navegación?", "A che ora è finita davvero la navigazione?", "Wann endete der Törn wirklich?"},
	// Carte publique « Couverture réseau » (RG-NAV-64, D-21dec26-09:02-641)
	{"Trous de réseau", "Zonas sin cobertura", "Zone senza rete", "Funklöcher"},
	{"Afficher sur la carte", "Mostrar en el mapa", "Mostra sulla mappa", "Auf der Karte zeigen"},
	{"Toucher la carte pour la passer en plein écran.", "Toque el mapa para verlo a pantalla completa.", "Tocca la mappa per vederla a schermo intero.", "Karte antippen für Vollbild."},
	{"Hachures \\ : Internet · hachures / : appels et SMS · croisées : les deux", "Rayado \\: Internet · rayado /: llamadas y SMS · cruzado: ambos", "Tratteggio \\: Internet · tratteggio /: chiamate e SMS · incrociato: entrambi", "Schraffur \\: Internet · Schraffur /: Anrufe und SMS · gekreuzt: beides"},
	{"Légende de la carte", "Leyenda del mapa", "Legenda della mappa", "Kartenlegende"},
	{"Couverture réseau", "Cobertura de red", "Copertura di rete", "Netzabdeckung"},
	{"Couverture du réseau mobile", "Cobertura de la red móvil", "Copertura della rete mobile", "Mobilfunkabdeckung"},
	{"Retour", "Volver", "Indietro", "Zurück"},
	{"Ma position", "Mi posición", "La mia posizione", "Meine Position"},
	// Écran « Instruments » (RG-NAV-73 à RG-NAV-75)
	{"Instruments", "Instrumentos", "Strumenti", "Instrumente"},
	{"Instrument précédent", "Instrumento anterior", "Strumento precedente", "Vorheriges Instrument"},
	{"Instrument suivant", "Instrumento siguiente", "Strumento successivo", "Nächstes Instrument"},
	{"Rose", "Rosa", "Rosa", "Kompass"},
	{"Rose & courbes", "Rosa y curvas", "Rosa e curve", "Kompass & Kurven"},
	{"Cap", "Rumbo", "Rotta", "Kurs"},
	{"Direct", "En directo", "In diretta", "Live"},
	{"degrés", "grados", "gradi", "Grad"},
	{"%s affichées", "%s visibles", "%s visibili", "%s angezeigt"},
	{"%s affichées, avant %s", "%s visibles, antes de las %s", "%s visibili, prima delle %s", "%s angezeigt, vor %s"},
	// Allures de « Polaire en direct » (RG-NAV-71)
	{"Allure", "Rumbo", "Andatura", "Kurs"},
	{"Angle du vent", "Ángulo del viento", "Angolo del vento", "Windwinkel"},
	{"Description", "Descripción", "Descrizione", "Beschreibung"},
	{"Info", "Info", "Info", "Info"},
	{"Allures du bateau, d'après sa polaire : la courbe en pointillé donne la vitesse optimale selon l'allure, pour la force du vent du moment ; les droites vertes, le meilleur angle de remontée au vent, à bâbord et à tribord ; les droites orange, le meilleur angle de descente : vers la destination quand elle est connue (meilleur VMG vers elle, à bâbord et à tribord), sinon au vent arrière. Ces angles donnent le meilleur VMG (Velocity Made Good), c'est-à-dire la vitesse de progression réelle vers le vent ou vers la destination. Les performances attendues dépendent de la force du vent : chaque courbe de la polaire correspond à une force. Évitez les angles où la courbe est proche du centre, surtout face au vent : le bateau y avance peu.", "Rumbos del barco, según su polar: la curva de puntos da la velocidad óptima según el rumbo, para la fuerza del viento del momento; las rectas verdes, el mejor ángulo de ceñida, a babor y a estribor; las rectas naranjas, el mejor ángulo de descenso: hacia el destino cuando se conoce (mejor VMG hacia él, a babor y a estribor), si no, en empopada. Estos ángulos dan el mejor VMG (Velocity Made Good), es decir, la velocidad real de avance hacia el viento o hacia el destino. El rendimiento esperado depende de la fuerza del viento: cada curva de la polar corresponde a una fuerza. Evite los ángulos donde la curva está cerca del centro, sobre todo proa al viento: el barco avanza poco.", "Andature della barca, secondo la sua polare: la curva tratteggiata dà la velocità ottimale per ogni andatura, per la forza del vento del momento; le rette verdi, il miglior angolo di bolina, a sinistra e a dritta; le rette arancioni, il miglior angolo di discesa: verso la destinazione quando è nota (miglior VMG verso di essa, a sinistra e a dritta), altrimenti in poppa. Questi angoli danno il miglior VMG (Velocity Made Good), cioè la velocità reale di avanzamento verso il vento o verso la destinazione. Le prestazioni attese dipendono dalla forza del vento: ogni curva della polare corrisponde a una forza. Evitate gli angoli in cui la curva è vicina al centro, soprattutto controvento: la barca avanza poco.", "Kurse des Bootes nach seiner Polare: Die gepunktete Kurve zeigt die optimale Geschwindigkeit je Kurs bei der aktuellen Windstärke; die grünen Linien den besten Am-Wind-Winkel, an Backbord und Steuerbord; die orangen Linien den besten Raumwind-Winkel: zum Ziel, wenn es bekannt ist (beste VMG zum Ziel, an Backbord und Steuerbord), sonst vor dem Wind. Diese Winkel ergeben die beste VMG (Velocity Made Good), also die tatsächliche Geschwindigkeit in Richtung Wind oder Ziel. Die erwartete Leistung hängt von der Windstärke ab: Jede Kurve der Polare entspricht einer Windstärke. Meiden Sie die Winkel, bei denen die Kurve nahe am Mittelpunkt liegt, vor allem gegen den Wind: Dort kommt das Boot kaum voran."},
	{"Recentrer", "Recentrar", "Ricentra", "Zentrieren"},
	{"Couverture du réseau", "Cobertura de la red", "Copertura della rete", "Netzabdeckung"},
	// Désabonnement (RG-NOT-12)
	{"Vous vous êtes désabonné : NautiLink n'envoie plus d'e-mails à cette adresse, sauf les alertes SOS, la confirmation d'adresse et le mot de passe oublié.",
		"Se ha dado de baja: NautiLink ya no envía correos a esta dirección, salvo las alertas SOS, la confirmación de dirección y la contraseña olvidada.",
		"Ha annullato l'iscrizione: NautiLink non invia più e-mail a questo indirizzo, tranne le allerte SOS, la conferma dell'indirizzo e la password dimenticata.",
		"Sie haben sich abgemeldet: NautiLink sendet keine E-Mails mehr an diese Adresse, außer SOS-Alarmen, Adressbestätigung und vergessenem Passwort."},
	{"Recevoir de nouveau les e-mails de NautiLink", "Volver a recibir los correos de NautiLink", "Ricevere di nuovo le e-mail di NautiLink", "NautiLink-E-Mails wieder erhalten"},
	{"Vous recevez de nouveau les e-mails de NautiLink.", "Vuelve a recibir los correos de NautiLink.", "Riceve di nuovo le e-mail di NautiLink.", "Sie erhalten wieder NautiLink-E-Mails."},
	{"Se désabonner", "Darse de baja", "Annulla l'iscrizione", "Abmelden"},
	{"Lien de désabonnement invalide", "Enlace de baja no válido", "Link di annullamento non valido", "Ungültiger Abmeldelink"},
	// Commun
	{"Bonjour,", "Hola:", "Buongiorno,", "Hallo,"},
	{" : ", ": ", ": ", ": "},
	{" :\n", ":\n", ":\n", ":\n"},
	{" à ", " a las ", " alle ", " um "},
	{", le ", ", el ", ", il ", ", am "},
	{" depuis ", " desde las ", " dalle ", " seit "},
	{" depuis le bateau ", " desde el barco ", " dalla barca ", " vom Boot "},
	{" sur le bateau ", " en el barco ", " sulla barca ", " auf dem Boot "},
	{"milles", "millas náuticas", "miglia nautiche", "Seemeilen"},
	{"aucun", "ninguno", "nessuno", "keine"},
	{"aucune", "ninguna", "nessuna", "keine"},
	{"Version bêta", "Versión beta", "Versione beta", "Beta-Version"},
	{"Mémo sécurité en mer", "Guía de seguridad en el mar", "Promemoria sicurezza in mare", "Merkblatt Sicherheit auf See"},
	{" COPIE", " COPIA", " COPIA", " KOPIE"},
	{"Navigation dans NautiLink : ", "Navegación en NautiLink: ", "Navigazione su NautiLink: ", "Törn in NautiLink: "},
	{"Voir la navigation dans NautiLink", "Ver la navegación en NautiLink", "Vedere la navigazione su NautiLink", "Törn in NautiLink ansehen"},
	{"Comment se désabonner : ", "Cómo darse de baja: ", "Come annullare l'iscrizione: ", "Abmelden: "},
	{"Comment se désabonner", "Cómo darse de baja", "Come annullare l'iscrizione", "Abmelden"},
	// Tableau du bateau des e-mails (mail_html.go)
	{"Carte", "Mapa", "Mappa", "Karte"},
	{"En attente de la position…", "Esperando la posición…", "In attesa della posizione…", "Warte auf Position…"},
	{"Bateau", "Barco", "Barca", "Boot"},
	{"Type", "Tipo", "Tipo", "Typ"},
	{"Longueur", "Eslora", "Lunghezza", "Länge"},
	{"Largeur", "Manga", "Larghezza", "Breite"},
	{"Immatriculation", "Matrícula", "Immatricolazione", "Kennzeichen"},
	{"Personnes à bord", "Personas a bordo", "Persone a bordo", "Personen an Bord"},
	{"Chef de bord", "Patrón", "Comandante", "Schiffsführer"},
	{"Port d'attache", "Puerto base", "Porto di armamento", "Heimathafen"},
	{"Moteur", "Motor", "Motore", "Motor"},
	{"Autonomie", "Autonomía", "Autonomia", "Reichweite"},
	{"Capacité en carburant", "Capacidad de combustible", "Capacità carburante", "Tankinhalt"},
	{"Vitesse", "Velocidad", "Velocità", "Geschwindigkeit"},
	{"Vent réel", "Viento real", "Vento reale", "Wahrer Wind"},
	{"Vent prévu", "Viento previsto", "Vento previsto", "Vorhergesagter Wind"},
	{"tribord", "estribor", "dritta", "Steuerbord"},
	{"bâbord", "babor", "sinistra", "Backbord"},
	{"Tirant d'eau", "Calado", "Pescaggio", "Tiefgang"},
	{"pieds", "pies", "piedi", "Fuß"},
	{"nœuds", "nudos", "nodi", "Knoten"},
	{"Unité de vitesse", "Unidad de velocidad", "Unità di velocità", "Geschwindigkeitseinheit"},
	{"Position", "Posición", "Posizione", "Position"},
	{"Dernière position", "Última posición", "Ultima posizione", "Letzte Position"},
	{"Dernière position connue", "Última posición conocida", "Ultima posizione nota", "Letzte bekannte Position"},
	{"Position actuelle", "Posición actual", "Posizione attuale", "Aktuelle Position"},
	{"Position choisie", "Posición elegida", "Posizione scelta", "Gewählte Position"},
	{"position choisie sur la carte", "posición elegida en el mapa", "posizione scelta sulla mappa", "auf der Karte gewählte Position"},
	// Comptes
	{"votre téléphone", "su teléfono", "il suo telefono", "Ihr Telefon"},
	{"Téléphone connecté à un autre compte", "Teléfono conectado a otra cuenta", "Telefono collegato a un altro account", "Telefon mit einem anderen Konto verbunden"},
	{"Confirmez votre adresse e-mail", "Confirme su dirección de correo electrónico", "Confermi il suo indirizzo e-mail", "Bestätigen Sie Ihre E-Mail-Adresse"},
	{"Navigations", "Navegaciones", "Navigazioni", "Fahrten"},
	{"Réunir vos comptes NautiLink", "Unir sus cuentas NautiLink", "Unire i suoi account NautiLink", "Ihre NautiLink-Konten zusammenführen"},
	{"Compte NautiLink bientôt supprimé", "Cuenta NautiLink eliminada pronto", "Account NautiLink presto eliminato", "NautiLink-Konto wird bald gelöscht"},
	{"Choisir un nouveau mot de passe", "Elegir una nueva contraseña", "Scegliere una nuova password", "Neues Passwort wählen"},
	{"Compte supprimé", "Cuenta eliminada", "Account eliminato", "Konto gelöscht"},
	// Amis et invitations
	{"toutes ses navigations, présentes et futures", "todas sus navegaciones, presentes y futuras", "tutte le sue navigazioni, presenti e future", "allen seinen Törns, aktuellen und künftigen"},
	{"une de ses navigations", "una de sus navegaciones", "una delle sue navigazioni", "einem seiner Törns"},
	{"toutes vos navigations, présentes et futures", "todas sus navegaciones, presentes y futuras", "tutte le sue navigazioni, presenti e future", "allen Ihren Törns, aktuellen und künftigen"},
	{"une de vos navigations", "una de sus navegaciones", "una delle sue navigazioni", "einem Ihrer Törns"},
	{"Pour accepter, ouvrez ce lien puis connectez-vous ou créez votre compte NautiLink :\n", "Para aceptar, abra este enlace y conéctese o cree su cuenta NautiLink:\n", "Per accettare, apra questo link, poi si colleghi o crei il suo account NautiLink:\n", "Zum Annehmen öffnen Sie diesen Link und melden Sie sich an oder erstellen Sie Ihr NautiLink-Konto:\n"},
	{"Ce lien est valable un mois.", "Este enlace es válido durante un mes.", "Questo link è valido un mese.", "Dieser Link ist einen Monat gültig."},
	{"Si vous ne connaissez pas cette personne, ignorez cet e-mail.", "Si no conoce a esta persona, ignore este correo.", "Se non conosce questa persona, ignori questa e-mail.", "Wenn Sie diese Person nicht kennen, ignorieren Sie diese E-Mail."},
	// Paramètres d'une navigation (journal de bord)
	{"tous les amis", "todos los amigos", "tutti gli amici", "alle Freunde"},
	{"ami supprimé", "amigo eliminado", "amico eliminato", "gelöschter Freund"},
	{"SOS seulement", "Solo SOS", "Solo SOS", "Nur SOS"},
	{"aucun ami", "ningún amigo", "nessun amico", "kein Freund"},
	{"Paramètres initiaux : bateau ", "Parámetros iniciales: barco ", "Parametri iniziali: barca ", "Anfangseinstellungen: Boot "},
	{" ; destination : ", "; destino: ", "; destinazione: ", "; Ziel: "},
	{" ; personnes à bord : ", "; personas a bordo: ", "; persone a bordo: ", "; Personen an Bord: "},
	{" ; positions automatiques : ", "; posiciones automáticas: ", "; posizioni automatiche: ", "; automatische Positionen: "},
	{" ; amis alertés : ", "; amigos alertados: ", "; amici allertati: ", "; alarmierte Freunde: "},
	{"Bateau : ", "Barco: ", "Barca: ", "Boot: "},
	{"Destination : ", "Destino: ", "Destinazione: ", "Ziel: "},
	{"Personnes à bord : ", "Personas a bordo: ", "Persone a bordo: ", "Personen an Bord: "},
	{"Positions automatiques : ", "Posiciones automáticas: ", "Posizioni automatiche: ", "Automatische Positionen: "},
	{"Amis alertés : ", "Amigos alertados: ", "Amici allertati: ", "Alarmierte Freunde: "},
	// Notifications et quota
	{"Nouvelle photo", "Nueva foto", "Nuova foto", "Neues Foto"},
	// Alerte de retard (PAN PAN PAN)
	{"Copie de l'alerte de retard, envoyée par e-mail à : ", "Copia de la alerta de retraso, enviada por correo electrónico a: ", "Copia dell'allerta di ritardo, inviata per e-mail a: ", "Kopie des Verspätungsalarms, per E-Mail gesendet an: "},
	{"Retard — ", "Retraso — ", "Ritardo — ", "Verspätung — "},
	{"Copie de la fin d'alerte, envoyée par e-mail à : ", "Copia del fin de alerta, enviada por correo electrónico a: ", "Copia della fine allerta, inviata per e-mail a: ", "Kopie der Alarmaufhebung, per E-Mail gesendet an: "},
	{"Fin d'alerte — ", "Fin de alerta — ", "Fine allerta — ", "Alarm aufgehoben — "},
	{"FIN D'ALERTE", "FIN DE ALERTA", "FINE ALLERTA", "ALARM AUFGEHOBEN"},
	{"l'alerte de retard est levée, la navigation est terminée.", "la alerta de retraso se ha levantado, la navegación ha terminado.", "l'allerta di ritardo è revocata, la navigazione è terminata.", "der Verspätungsalarm ist aufgehoben, der Törn ist beendet."},
	{" (position de ", " (posición de las ", " (posizione delle ", " (Position von "},
	{"ALERTE DE RETARD : aucune position de ", "ALERTA DE RETRASO: ninguna posición de ", "ALLERTA DI RITARDO: nessuna posizione di ", "VERSPÄTUNGSALARM: keine Position von "},
	{" reçue depuis ", " recibida desde las ", " ricevuta dalle ", " empfangen seit "},
	{"Aucune position connue.", "Ninguna posición conocida.", "Nessuna posizione nota.", "Keine bekannte Position."},
	{"Alerte de retard", "Alerta de retraso", "Allerta di ritardo", "Verspätungsalarm"},
	// SMS envoyés par le serveur (courts)
	{"longueur ", "eslora ", "lunghezza ", "Länge "},
	{"largeur ", "manga ", "larghezza ", "Breite "},
	{"1 personne à bord.", "1 persona a bordo.", "1 persona a bordo.", "1 Person an Bord."},
	{"%d personnes à bord.", "%d personas a bordo.", "%d persone a bordo.", "%d Personen an Bord."},
	{"Chef de bord : ", "Patrón: ", "Comandante: ", "Schiffsführer: "},
	{"Problème : ", "Problema: ", "Problema: ", "Problem: "},
	{"Position ", "Posición ", "Posizione ", "Position "},
	{"GPS NON DISPONIBLE", "GPS NO DISPONIBLE", "GPS NON DISPONIBILE", "GPS NICHT VERFÜGBAR"},
	{" (suite). Port d'attache : ", " (cont.). Puerto base: ", " (segue). Porto: ", " (Forts.). Heimathafen: "},
	{". Moteur : ", ". Motor: ", ". Motore: ", ". Motor: "},
	{". Autonomie : ", ". Autonomía: ", ". Autonomia: ", ". Reichweite: "},
	{". Carburant : ", ". Combustible: ", ". Carburante: ", ". Kraftstoff: "},
	{". Vitesse : ", ". Velocidad: ", ". Velocità: ", ". Geschw.: "},
	{". Largeur : ", ". Manga: ", ". Larghezza: ", ". Breite: "},
	{". Tirant d'eau : ", ". Calado: ", ". Pescaggio: ", ". Tiefgang: "},
	{"début de navigation", "inicio de navegación", "inizio navigazione", "Törnbeginn"},
	{"fin de navigation", "fin de navegación", "fine navigazione", "Törnende"},
	{"Suivre la navigation : ", "Seguir la navegación: ", "Seguire la navigazione: ", "Törn verfolgen: "},
	{" : aucune position de ", ": ninguna posición de ", ": nessuna posizione di ", ": keine Position von "},
	{"Dernière position ", "Última posición ", "Ultima posizione ", "Letzte Position "},
	{"Reçu", "Recibido", "Ricevuto", "Zugestellt"},
	{"Non reçu", "No recibido", "Non ricevuto", "Nicht zugestellt"},
	{"À envoyer", "Por enviar", "Da inviare", "Ausstehend"},
	{"Envoyé", "Enviado", "Inviato", "Gesendet"},
	{"Échec", "Fallo", "Non riuscito", "Fehlgeschlagen"},
	{"Non envoyé : plafond atteint", "No enviado: límite alcanzado", "Non inviato: limite raggiunto", "Nicht gesendet: Obergrenze erreicht"},
	{"Non envoyé : réservé à l'abonnement", "No enviado: reservado a la suscripción", "Non inviato: riservato all'abbonamento", "Nicht gesendet: nur mit Abonnement"},
	{"Non envoyé : SMS du serveur non réglés", "No enviado: SMS del servidor no configurados", "Non inviato: SMS del server non configurati", "Nicht gesendet: Server-SMS nicht eingerichtet"},
	{"Début", "Inicio", "Inizio", "Beginn"},
	{"Fin", "Fin", "Fine", "Ende"},
	// Alerte SOS
	{"ALERTE SOS envoyée par ", "ALERTA SOS enviada por ", "ALLARME SOS inviato da ", "SOS-ALARM gesendet von "},
	{"Problème rencontré : ", "Problema: ", "Problema: ", "Problem: "},
	{"GPS indisponible : aucune position connue.", "GPS no disponible: ninguna posición conocida.", "GPS non disponibile: nessuna posizione nota.", "GPS nicht verfügbar: keine bekannte Position."},
	{"GPS indisponible. Dernière position connue, pas nécessairement la position actuelle.", "GPS no disponible. Última posición conocida, no necesariamente la posición actual.", "GPS non disponibile. Ultima posizione nota, non necessariamente la posizione attuale.", "GPS nicht verfügbar. Letzte bekannte Position, nicht unbedingt die aktuelle Position."},
	{"Copie de votre alerte SOS, envoyée par e-mail à : ", "Copia de su alerta SOS, enviada por correo electrónico a: ", "Copia del suo allarme SOS, inviata per e-mail a: ", "Kopie Ihres SOS-Alarms, per E-Mail gesendet an: "},
	{"aucun ami avec e-mail", "ningún amigo con correo electrónico", "nessun amico con e-mail", "kein Freund mit E-Mail-Adresse"},
	{"Copie de la position de votre alerte SOS, envoyée par e-mail à : ", "Copia de la posición de su alerta SOS, enviada por correo electrónico a: ", "Copia della posizione del suo allarme SOS, inviata per e-mail a: ", "Kopie der Position Ihres SOS-Alarms, per E-Mail gesendet an: "},
	{"Position de l'alerte SOS envoyée par ", "Posición de la alerta SOS enviada por ", "Posizione dell'allarme SOS inviato da ", "Position des SOS-Alarms von "},
	// Début et fin de navigation
	{"Copie de l'e-mail de début envoyé à : ", "Copia del correo de inicio enviado a: ", "Copia dell'e-mail di inizio inviata a: ", "Kopie der Start-E-Mail, gesendet an: "},
	{"Copie de l'e-mail de fin envoyé à : ", "Copia del correo de fin enviado a: ", "Copia dell'e-mail di fine inviata a: ", "Kopie der End-E-Mail, gesendet an: "},
	{"Copie de l'e-mail météo du début envoyé à : ", "Copia del correo meteorológico de inicio enviado a: ", "Copia dell'e-mail meteo di inizio inviata a: ", "Kopie der Wetter-E-Mail zum Start, gesendet an: "},
	{"Fin de navigation", "Fin de la navegación", "Fine della navigazione", "Törnende"},
	{"Pour ne plus recevoir ces e-mails, décochez « E-mail au début d'une navigation » dans votre compte NautiLink.", "Para dejar de recibir estos correos, desmarque «Correo al inicio de una navegación» en su cuenta NautiLink.", "Per non ricevere più queste e-mail, deselezioni «E-mail all'inizio di una navigazione» nel suo account NautiLink.", "Um diese E-Mails nicht mehr zu erhalten, deaktivieren Sie „E-Mail beim Start eines Törns“ in Ihrem NautiLink-Konto."},
	{"pression ", "presión ", "pressione ", "Luftdruck "},
	{" — météo au départ à ", " — meteorología a la salida a las ", " — meteo alla partenza alle ", " — Wetter beim Start um "},
	// Journal de bord, trace et incident (PAN PAN PAN)
	{"Début de navigation", "Inicio de la navegación", "Inizio della navigazione", "Törnbeginn"},
	{"Position automatique", "Posición automática", "Posizione automatica", "Automatische Position"},
	{"Position envoyée", "Posición enviada", "Posizione inviata", "Gesendete Position"},
	{"Note", "Nota", "Nota", "Notiz"},
	{"Photo", "Foto", "Foto", "Foto"},
	{"Note vocale", "Nota de voz", "Nota vocale", "Sprachnotiz"},
	{"Incident - avarie", "Incidente - avería", "Incidente - avaria", "Zwischenfall - Schaden"},
	{"Paramètres navigation", "Parámetros de la navegación", "Parametri della navigazione", "Törneinstellungen"},
	{"GPS non disponible", "GPS no disponible", "GPS non disponibile", "GPS nicht verfügbar"},
	{"Trace de votre navigation « ", "Traza de su navegación «", "Traccia della sua navigazione «", "Track Ihres Törns „"},
	{" » (", "» (", "» (", "“ ("},
	{"Journal de bord de votre navigation « ", "Cuaderno de bitácora de su navegación «", "Giornale di bordo della sua navigazione «", "Logbuch Ihres Törns „"},
	{"INCIDENT - AVARIE signalé par ", "INCIDENTE - AVERÍA señalado por ", "INCIDENTE - AVARIA segnalato da ", "ZWISCHENFALL - SCHADEN gemeldet von "},
	{"Photo jointe à l'incident : à voir sur la page de la navigation.", "Foto adjunta al incidente: puede verla en la página de la navegación.", "Foto allegata all'incidente: visibile nella pagina della navigazione.", "Foto zum Zwischenfall: auf der Seite des Törns ansehen."},
	{"Note vocale jointe à l'incident : à écouter sur la page de la navigation.", "Nota de voz adjunta al incidente: puede escucharla en la página de la navegación.", "Nota vocale allegata all'incidente: ascoltabile nella pagina della navigazione.", "Sprachnotiz zum Zwischenfall: auf der Seite des Törns anhören."},
	{"Copie de votre incident - avarie, envoyé par e-mail à : ", "Copia de su incidente - avería, enviada por correo electrónico a: ", "Copia del suo incidente - avaria, inviata per e-mail a: ", "Kopie Ihres Zwischenfalls - Schadens, per E-Mail gesendet an: "},
	// Liste des navigations
	{"n° ", "n.º ", "n. ", "Nr. "},
	{"en cours", "en curso", "in corso", "läuft"},
	{" vers ", " hacia ", " verso ", " nach "},
	// Application web : choix de la langue et quelques libellés
	{"Langue", "Idioma", "Lingua", "Sprache"},
	{"Langue des pages de l'Application web et des e-mails que vous recevez.", "Idioma de las páginas de la aplicación web y de los correos que recibe.", "Lingua delle pagine dell'applicazione web e delle e-mail che riceve.", "Sprache der Seiten der Web-App und der E-Mails, die Sie erhalten."},
	{"Langue invalide : fr, en, es, it ou de.", "Idioma no válido: fr, en, es, it o de.", "Lingua non valida: fr, en, es, it o de.", "Ungültige Sprache: fr, en, es, it oder de."},
	// Météo du journal de bord (RG-NAV-57, TODO-6.60)
	{"Météo", "Meteo", "Meteo", "Wetter"},
	{"Vent %d nœuds, rafales %d nœuds, %d°", "Viento %d nudos, rachas %d nudos, %d°", "Vento %d nodi, raffiche %d nodi, %d°", "Wind %d Knoten, Böen %d Knoten, %d°"},
	{"Vent %d nœuds, %d°", "Viento %d nudos, %d°", "Vento %d nodi, %d°", "Wind %d Knoten, %d°"},
	// Positions de la navigation en cours (D-400)
	{"Envois position", "Posición enviada", "Posizione inviata", "Position gesendet"},
	{"prochain", "siguiente", "prossima", "nächste"},
	// SMS préremplis de l'Application web (D-411, TODO-6.80)
	{"Envoyer les SMS", "Enviar los SMS", "Invia gli SMS", "SMS senden"},
	{"copie", "copia", "copia", "Kopie"},
	{"SMS", "SMS", "SMS", "SMS"},
	// Compte par défaut de l'Application web (TODO-6.82)
	{"Avertissement", "Advertencia", "Avvertenza", "Warnhinweis"},
	{"Compte sans mot de passe de cet appareil", "Cuenta sin contraseña de este dispositivo", "Account senza password di questo dispositivo", "Konto ohne Passwort dieses Geräts"},
	{"Ce navigateur Internet porte un compte sans mot de passe qui a des amis ou des navigations.", "Este navegador tiene una cuenta sin contraseña con amigos o navegaciones.", "Questo browser ha un account senza password con amici o navigazioni.", "Dieser Browser enthält ein Konto ohne Passwort mit Freunden oder Törns."},
	{"Fusionner", "Fusionar", "Unisci", "Zusammenführen"},
	{"Garder sur cet appareil", "Conservar en este dispositivo", "Conserva su questo dispositivo", "Auf diesem Gerät behalten"},
	{"Il est repris quand vous quittez ce compte.", "Se recupera cuando sale de esta cuenta.", "Viene ripreso quando esci da questo account.", "Es wird wieder geöffnet, wenn Sie dieses Konto verlassen."},
	// Notifications du navigateur Internet (TODO-6.81)
	{"Notifications de ce navigateur Internet : mêmes types, même page fermée. Sur iPhone, ajoutez d'abord l'Application web à l'écran d'accueil (iOS 16.4 ou plus récent).", "Notificaciones de este navegador: mismos tipos, incluso con la página cerrada. En iPhone, añada primero la aplicación web a la pantalla de inicio (iOS 16.4 o posterior).", "Notifiche di questo browser: stessi tipi, anche a pagina chiusa. Su iPhone, aggiungi prima l'applicazione web alla schermata Home (iOS 16.4 o successivo).", "Benachrichtigungen dieses Browsers: gleiche Arten, auch bei geschlossener Seite. Auf dem iPhone fügen Sie die Web-App zuerst zum Home-Bildschirm hinzu (iOS 16.4 oder neuer)."},
	{"Notifications activées sur ce navigateur Internet.", "Notificaciones activadas en este navegador.", "Notifiche attivate su questo browser.", "Benachrichtigungen in diesem Browser aktiviert."},
	{"Notifications non activées sur ce navigateur Internet.", "Notificaciones no activadas en este navegador.", "Notifiche non attivate su questo browser.", "Benachrichtigungen in diesem Browser nicht aktiviert."},
	{"Notifications refusées : autorisez-les dans les réglages du site de votre navigateur Internet.", "Notificaciones rechazadas: autorícelas en los ajustes del sitio de su navegador.", "Notifiche rifiutate: consentile nelle impostazioni del sito del tuo browser.", "Benachrichtigungen abgelehnt: erlauben Sie sie in den Website-Einstellungen Ihres Browsers."},
	{"Ce navigateur Internet ne reçoit pas de notifications.", "Este navegador no recibe notificaciones.", "Questo browser non riceve notifiche.", "Dieser Browser empfängt keine Benachrichtigungen."},
	{"Abonnement impossible pour le moment.", "Suscripción imposible por el momento.", "Iscrizione impossibile per il momento.", "Abonnieren derzeit nicht möglich."},
	{"Activer les notifications", "Activar las notificaciones", "Attiva le notifiche", "Benachrichtigungen aktivieren"},
	{"Désactiver les notifications", "Desactivar las notificaciones", "Disattiva le notifiche", "Benachrichtigungen deaktivieren"},
	{"Touchez chaque nom pour ouvrir le SMS SOS prérempli, puis « Envoyer ». Avec l'abonnement, NautiLink envoie aussi le SMS SOS à tous vos amis.",
		"Toque cada nombre para abrir el SMS SOS prellenado y luego « Enviar ». Con la suscripción, NautiLink también envía el SMS SOS a todos sus amigos.",
		"Tocca ogni nome per aprire l'SMS SOS precompilato, poi « Invia ». Con l'abbonamento, NautiLink invia anche l'SMS SOS a tutti i tuoi amici.",
		"Tippen Sie auf jeden Namen, um die vorausgefüllte SOS-SMS zu öffnen, dann auf « Senden ». Mit dem Abonnement sendet NautiLink die SOS-SMS auch an alle Ihre Freunde."},
	{"Touchez chaque nom pour ouvrir le SMS prérempli, puis « Envoyer ». Avec l'abonnement, NautiLink envoie le SMS 10 minutes après aux amis dont vous n'avez pas ouvert le SMS.",
		"Toque cada nombre para abrir el SMS prellenado y luego « Enviar ». Con la suscripción, NautiLink envía el SMS 10 minutos después a los amigos cuyo SMS no abrió.",
		"Tocca ogni nome per aprire l'SMS precompilato, poi « Invia ». Con l'abbonamento, NautiLink invia l'SMS 10 minuti dopo agli amici di cui non hai aperto l'SMS.",
		"Tippen Sie auf jeden Namen, um die vorausgefüllte SMS zu öffnen, dann auf « Senden ». Mit dem Abonnement sendet NautiLink die SMS 10 Minuten später an die Freunde, deren SMS Sie nicht geöffnet haben."},
	{"« SMS » cochée, l'ami reçoit les SMS de cette navigation selon vos réglages des SMS. Sur un téléphone, la page ouvre chaque SMS prérempli ; avec l'abonnement et un compte validé, NautiLink envoie ceux que vous n'avez pas ouverts, 10 minutes après, ou tout de suite depuis un ordinateur.",
		"« SMS » marcada, el amigo recibe los SMS de esta navegación según sus ajustes de SMS. En un teléfono, la página abre cada SMS prellenado; con la suscripción y una cuenta validada, NautiLink envía los que no abrió, 10 minutos después, o de inmediato desde un ordenador.",
		"« SMS » selezionata, l'amico riceve gli SMS di questa navigazione secondo le tue impostazioni SMS. Su un telefono, la pagina apre ogni SMS precompilato; con l'abbonamento e un account convalidato, NautiLink invia quelli che non hai aperto, 10 minuti dopo, o subito da un computer.",
		"« SMS » angekreuzt, erhält der Freund die SMS dieses Törns gemäß Ihren SMS-Einstellungen. Auf einem Telefon öffnet die Seite jede vorausgefüllte SMS; mit dem Abonnement und einem bestätigten Konto sendet NautiLink die nicht geöffneten 10 Minuten später, oder sofort von einem Computer aus."},
}

// Texte anglais du message d'erreur de la langue, ajouté ici pour garder
// langue_textes.go tel quel.
func init() {
	anglais["Langue invalide : fr, en, es, it ou de."] = "Invalid language: fr, en, es, it or de."
	anglais["Vous vous êtes désabonné : NautiLink n'envoie plus d'e-mails à cette adresse, sauf les alertes SOS, la confirmation d'adresse et le mot de passe oublié."] = "You have unsubscribed: NautiLink no longer sends e-mails to this address, except SOS alerts, address confirmation and forgotten password."
	anglais["Recevoir de nouveau les e-mails de NautiLink"] = "Receive NautiLink e-mails again"
	anglais["Vous recevez de nouveau les e-mails de NautiLink."] = "You receive NautiLink e-mails again."
	anglais["Se désabonner"] = "Unsubscribe"
	anglais["Recentrer"] = "Recenter"
	anglais["Couverture du réseau"] = "Network coverage"
	anglais["Info"] = "Info"
	anglais["Allure"] = "Point of sail"
	anglais["Angle du vent"] = "Wind angle"
	anglais["Description"] = "Description"
	anglais["Allures du bateau, d'après sa polaire : la courbe en pointillé donne la vitesse optimale selon l'allure, pour la force du vent du moment ; les droites vertes, le meilleur angle de remontée au vent, à bâbord et à tribord ; les droites orange, le meilleur angle de descente : vers la destination quand elle est connue (meilleur VMG vers elle, à bâbord et à tribord), sinon au vent arrière. Ces angles donnent le meilleur VMG (Velocity Made Good), c'est-à-dire la vitesse de progression réelle vers le vent ou vers la destination. Les performances attendues dépendent de la force du vent : chaque courbe de la polaire correspond à une force. Évitez les angles où la courbe est proche du centre, surtout face au vent : le bateau y avance peu."] = "Boat's points of sail, from its polar: the dotted curve gives the optimal speed for each point of sail, for the current wind strength; the green lines, the best upwind angle, to port and starboard; the orange lines, the best downwind angle: towards the destination when it is known (best VMG towards it, to port and starboard), otherwise dead downwind. These angles give the best VMG (Velocity Made Good), that is the real speed of progress towards the wind or towards the destination. Expected performance depends on the wind strength: each curve of the polar is one wind strength. Avoid the angles where the curve is close to the centre, especially head to wind: the boat makes little headway there."
	anglais["Lien de désabonnement invalide"] = "Invalid unsubscribe link"
	for fr, en := range map[string]string{
		"Vent %d nœuds, rafales %d nœuds, %d°": "Wind %d knots, gusts %d knots, %d°", "Vent %d nœuds, %d°": "Wind %d knots, %d°"} {
		anglais[fr] = en
	}
}

// catalogues : textesAutres par langue (« es », « it », « de »).
var catalogues = func() map[string]map[string]string {
	c := map[string]map[string]string{"es": {}, "it": {}, "de": {}}
	for _, t := range textesAutres {
		c["es"][t.fr], c["it"][t.fr], c["de"][t.fr] = t.es, t.it, t.de
	}
	return c
}()
