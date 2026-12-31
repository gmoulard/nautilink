// « Positions GPS » de « Paramètres » (RG-PRM-14) : la barre de
// « Personnalisé » s'affiche quand ce profil est choisi et montre son délai.
(function () {
  "use strict";
  var zone = document.getElementById("delai-gps");
  if (!zone) { return; }
  var crans = zone.getAttribute("data-crans").split("|");
  var barre = zone.querySelector("input[type=range]");
  var SECONDES = [1, 2, 5, 10, 15, 30, 60, 120, 300, 600, 900, 1200, 1800, 2700, 3600];
  function dessiner() {
    var choisi = zone.querySelector("input[name=profilGps]:checked");
    var perso = !!choisi && choisi.value === "perso";
    document.getElementById("barre-gps").hidden = !perso;
    document.getElementById("delai-perso").textContent = crans[barre.value];
    var s = !choisi ? 300 : perso ? SECONDES[barre.value] : Number(choisi.value);
    document.getElementById("alerte-gps").hidden = s >= 60;
  }
  zone.addEventListener("change", dessiner);
  barre.addEventListener("input", dessiner);
  dessiner();
}());
