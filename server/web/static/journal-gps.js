// Journal des positions du GPS de la navigation en cours (RG-NAV-67,
// RG-NAV-68, D-443) : toutes les positions reçues par les pages de la
// navigation, gardées par le navigateur Internet (jamais envoyées) ;
// « Vitesse & cap » et « Polaire en direct » en refont leurs historiques,
// « Carte » en trace le trajet. Repart de zéro quand une autre navigation
// commence. Une mesure : [heure, latitude, longitude, précision, vitesse,
// route].
(function () {
  "use strict";
  var CLE = "nautilink.journalGps", ECRITURE_MS = 30000;
  var donnees = null, ecrit = 0;
  function lire() {
    if (donnees) { return donnees; }
    try { donnees = JSON.parse(window.localStorage.getItem(CLE) || "null"); } catch (e) { donnees = null; }
    return donnees;
  }
  function garder() {
    if (!donnees) { return; }
    ecrit = Date.now();
    try { window.localStorage.setItem(CLE, JSON.stringify(donnees)); } catch (e) { /* gardé pour cette page */ }
  }
  function nombre(x) { return typeof x === "number" && isFinite(x) ? x : null; }
  window.addEventListener("pagehide", garder);
  window.NautiJournal = {
    mesures: function (id) {
      var d = lire();
      return d && d.id === id && d.m instanceof Array ? d.m : [];
    },
    ajouter: function (id, p) {
      var d = lire();
      if (!d || d.id !== id || !(d.m instanceof Array)) { d = donnees = { id: id, m: [] }; ecrit = 0; }
      var der = d.m[d.m.length - 1], c = p.coords;
      if (der && p.timestamp <= der[0]) { return; }
      d.m.push([p.timestamp, c.latitude, c.longitude, nombre(c.accuracy), nombre(c.speed), nombre(c.heading)]);
      if (Date.now() - ecrit >= ECRITURE_MS) { garder(); }
    },
    position: function (x) {
      return { timestamp: x[0], coords: { latitude: x[1], longitude: x[2], accuracy: x[3], speed: x[4], heading: x[5] } };
    }
  };
}());
