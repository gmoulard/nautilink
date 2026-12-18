// Suppression d'un bateau, comme l'iPhone (RG-BAT-07, D-413) : boîte
// « Supprimer ce bateau ? », puis, si le bateau a des navigations (le
// serveur répondrait confirmation_requise), « Supprimer aussi ses
// navigations ? ». Sans JavaScript, le serveur affiche les mêmes
// confirmations en pages.
(function () {
  document.querySelectorAll("form.suppression-bateau").forEach(function (f) {
    f.addEventListener("submit", function (e) {
      if (!window.confirm(f.dataset.question)) { e.preventDefault(); return; }
      var champs = [["confirme", "1"]];
      if (f.dataset.navigations) {
        if (!window.confirm(f.dataset.navigations)) { e.preventDefault(); return; }
        champs.push(["navigations", "1"]);
      }
      champs.forEach(function (c) {
        var i = document.createElement("input");
        i.type = "hidden"; i.name = c[0]; i.value = c[1];
        f.appendChild(i);
      });
    });
  });
})();
