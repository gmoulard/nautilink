// Destination choisie sur une carte (RG-NAV-04, D-331) : la cible à droite
// du champ de la destination ouvre la fenêtre « Destination sur la carte »
// (carte de static/conduite.js) ; le point touché est nommé par le serveur
// (GET /lieu, géocodage inverse) et « Valider » met ce nom dans le champ.
// Les coordonnées ne sont jamais écrites dans le champ.
(function () {
  "use strict";
  var fenetre = document.getElementById("choix-destination");
  if (!fenetre || typeof fenetre.showModal !== "function" || !window.nlPreparerCarte) {
    return; // sans fenêtre : la destination se tape
  }
  var base = (document.querySelector('script[src$="/static/destination.js"]').getAttribute("src") || "").replace(/\/static\/destination\.js$/, "");
  var carte = fenetre.querySelector(".choix-carte");
  var etat = fenetre.querySelector("[data-nom-lieu]");
  var valider = fenetre.querySelector("[data-valider]");
  var champ = null, nom = null, demande = 0;

  function montrer(texte, erreur) {
    etat.textContent = texte;
    etat.className = erreur ? "nom-lieu aide" : "nom-lieu";
  }

  carte.addEventListener("nl-point", function (ev) {
    var n = ++demande;
    nom = null;
    valider.disabled = true;
    montrer(fenetre.getAttribute("data-recherche"), true);
    var q = "?latitude=" + ev.detail.latitude.toFixed(5) + "&longitude=" + ev.detail.longitude.toFixed(5);
    fetch(base + "/lieu" + q, { credentials: "same-origin", headers: { Accept: "application/json" } })
      .then(function (r) { if (!r.ok) { throw new Error(r.status); } return r.json(); })
      .then(function (j) {
        if (n !== demande) { return; }
        if (j && j.nom) {
          nom = j.nom;
          valider.disabled = false;
          montrer(nom, false);
        } else {
          montrer(fenetre.getAttribute("data-sans-nom"), true);
        }
      })
      .catch(function () {
        if (n === demande) { montrer(fenetre.getAttribute("data-erreur"), true); }
      });
  });

  // Délégation : la partie « Paramètres navigation » est redessinée par la
  // mise à jour en direct (static/navigation.js).
  document.addEventListener("click", function (ev) {
    var b = ev.target.closest && ev.target.closest("[data-cible-destination]");
    if (!b) { return; }
    champ = document.getElementById(b.getAttribute("data-cible-destination"));
    nom = null;
    demande++;
    valider.disabled = true;
    montrer("", false);
    fenetre.showModal();
    window.nlPreparerCarte(carte);
  });
  function montrerCibles() {
    Array.prototype.forEach.call(document.querySelectorAll("[data-cible-destination]"), function (b) { b.hidden = false; });
  }
  montrerCibles();
  new MutationObserver(montrerCibles).observe(document.body, { childList: true, subtree: true });

  valider.addEventListener("click", function () {
    if (champ && nom) {
      champ.value = nom;
      champ.dispatchEvent(new Event("input", { bubbles: true }));
      champ.dispatchEvent(new Event("change", { bubbles: true }));
    }
    fenetre.close();
  });
  fenetre.querySelector("[data-fermer]").addEventListener("click", function () { fenetre.close(); });
})();

// « Ajouter un bateau » du menu des bateaux de « Démarrer navigation »
// (RG-NAV-02) : ouvre la page « Bateaux » à son formulaire d'ajout.
(function () {
  var menu = document.getElementById("bateauId");
  if (!menu || !menu.getAttribute("data-ajout")) { return; }
  menu.addEventListener("change", function () {
    if (menu.value === "nouveau") { window.location.href = menu.getAttribute("data-ajout"); }
  });
}());
