// Mode nuit de la page de la navigation en cours et de « Vitesse & cap »
// (RG-NAV-46, D-344) : fond noir, textes rouges. Le choix est gardé tant que
// l'onglet reste ouvert, la page étant rechargée à chaque envoi. Chargé au
// début de la page, avant son affichage.
(function () {
  "use strict";
  var racine = document.documentElement;
  var anglais = racine.lang === "en";
  var LUNE = "M20 14.5A8 8 0 1 1 9.5 4a6.5 6.5 0 0 0 10.5 10.5z";
  var SOLEIL = "M12 7a5 5 0 1 0 0 10a5 5 0 1 0 0-10M12 1v2M12 21v2M4.2 4.2l1.4 1.4M18.4 18.4l1.4 1.4M1 12h2M21 12h2M4.2 19.8l1.4-1.4M18.4 5.6l1.4-1.4";

  function lire() {
    try { return window.sessionStorage.getItem("nuit") === "1"; } catch (e) { return false; }
  }
  function boutons(oui) {
    var libelle = oui ? (anglais ? "Day mode" : "Mode jour") : (anglais ? "Night mode" : "Mode nuit");
    Array.prototype.forEach.call(document.querySelectorAll("button.mode-nuit"), function (b) {
      b.hidden = false;
      b.setAttribute("aria-label", libelle);
      b.title = libelle;
      b.querySelector("path").setAttribute("d", oui ? SOLEIL : LUNE);
    });
  }
  function regler(oui) {
    racine.classList.toggle("nuit", oui);
    try { window.sessionStorage.setItem("nuit", oui ? "1" : "0"); } catch (e) { /* choix non gardé */ }
    boutons(oui);
  }

  if (lire()) { racine.classList.add("nuit"); }
  document.addEventListener("DOMContentLoaded", function () {
    boutons(racine.classList.contains("nuit"));
    document.addEventListener("click", function (ev) {
      if (ev.target.closest && ev.target.closest("button.mode-nuit")) { regler(!racine.classList.contains("nuit")); }
    });
  });
}());
