// Mise à jour en direct de la page d'une navigation en cours (TODO-6.2,
// 08-architecture.md §4) : toutes les 30 secondes, relit la partie « en
// direct » avec le curseur du journal ; le serveur répond 204 si rien n'a
// changé. Arrêt à la fin de la navigation.
(function () {
  "use strict";
  // Dernier vent reçu toujours sur deux lignes (RG-NAV-56, D-420) :
  // direction en clair si elle tient, sinon abrégée, puis nœuds abrégés ;
  // police réduite seulement en dernier recours.
  function ajusterVent() {
    Array.prototype.forEach.call(document.querySelectorAll(".dernier-vent .vent-ligne, .dernier-vent .vent-source"), function (l) {
      l.style.fontSize = "";
      if (!l.clientWidth) { return; }
      var formes = ["data-complet", "data-abrege", "data-court"].map(function (a) { return l.getAttribute(a); })
        .filter(function (t) { return t; });
      for (var i = 0; i < formes.length; i++) {
        l.textContent = formes[i];
        if (l.scrollWidth <= l.clientWidth) { return; }
      }
      var taille = parseFloat(window.getComputedStyle(l).fontSize);
      while (l.scrollWidth > l.clientWidth && taille > 8) {
        taille -= 0.5;
        l.style.fontSize = taille + "px";
      }
    });
  }
  ajusterVent();
  window.addEventListener("resize", ajusterVent);
  var zone = document.getElementById("direct");
  var journal = document.getElementById("direct-journal");
  var parametres = document.getElementById("direct-parametres");
  var annonce = document.getElementById("maj");
  if (!zone || !window.fetch || zone.getAttribute("data-etat") !== "en_cours") {
    return;
  }
  var delai = 30000;
  var attente = 0; // D-456 : délai imposé par un serveur chargé (503, 429)

  function plusTard() {
    if (zone.getAttribute("data-etat") === "en_cours") {
      window.setTimeout(relire, Math.max(delai, attente));
      attente = 0;
    }
  }

  function noter(reponse) {
    var curseur = reponse.headers.get("X-Curseur");
    var version = reponse.headers.get("X-Version");
    var etat = reponse.headers.get("X-Etat");
    if (curseur) { zone.setAttribute("data-curseur", curseur); }
    if (version) { zone.setAttribute("data-version", version); }
    if (etat) { zone.setAttribute("data-etat", etat); }
  }

  function heure() {
    var d = new Date();
    return ("0" + d.getHours()).slice(-2) + ":" + ("0" + d.getMinutes()).slice(-2);
  }

  function relire() {
    var actif = document.activeElement;
    if (actif && (zone.contains(actif) || journal && journal.contains(actif) || parametres && parametres.contains(actif)) &&
      /^(INPUT|TEXTAREA|SELECT)$/.test(actif.tagName)) {
      plusTard();
      return;
    }
    var adresse = zone.getAttribute("data-adresse") + "?depuis=" + encodeURIComponent(zone.getAttribute("data-curseur")) +
      "&version=" + encodeURIComponent(zone.getAttribute("data-version")) +
      (zone.getAttribute("data-couverture") ? "&couverture=1" : "");
    window.fetch(adresse, { credentials: "same-origin", cache: "no-store" }).then(function (reponse) {
      if (reponse.status === 204) {
        noter(reponse);
        return null;
      }
      if (reponse.status === 503 || reponse.status === 429) {
        var ra = parseInt(reponse.headers.get("Retry-After"), 10);
        attente = Math.min(ra > 0 ? ra * 1000 : delai, 300000) * (1 + Math.random() * 0.25);
        if (annonce) {
          annonce.textContent = document.documentElement.lang === "en"
            ? "Server very busy, new try in " + Math.round(attente / 1000) + " s."
            : "Serveur très chargé, nouvel essai dans " + Math.round(attente / 1000) + " s.";
        }
        return null;
      }
      if (reponse.status !== 200) {
        return null;
      }
      return reponse.text().then(function (html) {
        // Deux parties (RG-WEB-12) : le haut de la page et le journal de
        // bord, placé après les amis.
        var recu = document.createElement("div");
        recu.innerHTML = html;
        // « Paramètres navigation » changés ailleurs (D-220) : formulaire
        // repris, ouvert s'il l'était.
        var ouvert = parametres && parametres.querySelector("details[open]");
        Array.prototype.forEach.call(recu.querySelectorAll("[data-partie]"), function (p) {
          var cible = document.getElementById(p.getAttribute("data-partie"));
          // Texte sélectionné dans cette partie (copier-coller pendant la
          // navigation) : elle est reprise à la prochaine mise à jour.
          var choix = window.getSelection ? window.getSelection() : null;
          if (cible && choix && !choix.isCollapsed && cible.contains(choix.anchorNode)) { return; }
          if (cible) { cible.innerHTML = p.innerHTML; }
        });
        ajusterVent();
        if (ouvert && parametres.querySelector("details")) { parametres.querySelector("details").open = true; }
        noter(reponse);
        if (annonce) {
          var anglais = document.documentElement.lang === "en"; // D-231
          annonce.textContent = zone.getAttribute("data-etat") === "en_cours"
            ? (anglais ? "Page updated at " : "Page mise à jour à ") + heure() + "."
            : (anglais ? "The trip is over." : "La navigation est terminée.");
        }
      });
    }).catch(function () { return null; }).then(plusTard);
  }

  plusTard();
}());
