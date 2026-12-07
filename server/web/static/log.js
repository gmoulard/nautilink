// Log de nav (TODO-6.21) : la fenêtre d'aperçu d'une navigation s'ouvre à
// droite de la ligne, en dessous, ou au-dessus quand la place manque en bas
// de l'écran (selon le défilement). Sans JavaScript : toujours en dessous.
(function () {
  // Titre « Log de nav de <navigateur> sur <bateau> » : ouvre ou ferme la
  // liste du bateau ; à l'arrivée, seul le log marqué ouvert l'est (D-250).
  // Sans JavaScript, toutes les listes restent ouvertes.
  document.querySelectorAll("button.ouvre-log").forEach(function (b) {
    var liste = document.getElementById(b.getAttribute("aria-controls"));
    if (!liste) return;
    liste.hidden = b.getAttribute("aria-expanded") !== "true";
    b.addEventListener("click", function () {
      var ouvert = liste.hidden;
      liste.hidden = !ouvert;
      b.setAttribute("aria-expanded", ouvert ? "true" : "false");
    });
  });
  function placer(li) {
    var bulle = li.querySelector(".bulle");
    if (!bulle) return;
    li.classList.remove("au-dessus");
    var r = bulle.getBoundingClientRect();
    if (r.height === 0) return;
    var haut = li.getBoundingClientRect().top;
    if (r.bottom > window.innerHeight && haut > r.height + 8) {
      li.classList.add("au-dessus");
    }
  }
  var actif = null;
  document.querySelectorAll("ul.log li.navigation").forEach(function (li) {
    function ouvrir() { actif = li; placer(li); }
    li.addEventListener("mouseenter", ouvrir);
    li.addEventListener("focusin", ouvrir);
    li.addEventListener("mouseleave", function () { if (actif === li) actif = null; });
  });
  window.addEventListener("scroll", function () { if (actif) placer(actif); }, { passive: true });
})();
