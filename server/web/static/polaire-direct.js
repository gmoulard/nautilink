// « Polaire en direct » (RG-NAV-63, D-384) : pendant la navigation, relit
// l'image de la polaire toutes les 30 secondes ; « Rejouer » charge une
// suite d'images, du premier point au moment montré, et les fait défiler
// en 10 secondes, puis revient au direct. Images en SVG faites par le
// serveur, mises dans la page (pas de style en ligne : Content-Security-Policy).
(function () {
  "use strict";
  var zone = document.getElementById("polaire-direct");
  var cadre = document.getElementById("image-polaire");
  var bouton = document.getElementById("rejouer-polaire");
  if (!zone || !cadre || !window.fetch) { return; }
  var adresse = zone.getAttribute("data-adresse");
  var unite = zone.getAttribute("data-unite");
  var enCours = zone.getAttribute("data-encours") === "true";
  var nombre = parseInt(zone.getAttribute("data-images"), 10) || 40;
  var dureeRejeu = 10000;
  var rejeu = false;

  function image(moment) {
    var u = adresse + "?unite=" + encodeURIComponent(unite);
    if (moment) { u += "&a=" + encodeURIComponent(moment.toISOString().replace(/\.\d+Z$/, "Z")); }
    return window.fetch(u, { credentials: "same-origin", cache: "no-store" }).then(function (r) {
      return r.status === 200 ? r.text() : null;
    }).catch(function () { return null; });
  }

  function montrer(svg) {
    if (svg) { cadre.innerHTML = svg; }
  }

  function direct() {
    if (!enCours) { return; }
    window.setTimeout(function () {
      if (!rejeu) { image(null).then(montrer); }
      direct();
    }, 30000);
  }

  if (bouton) {
    bouton.addEventListener("click", function () {
      if (rejeu) { return; }
      var debut = new Date(zone.getAttribute("data-debut"));
      var fin = enCours ? new Date() : new Date(zone.getAttribute("data-fin"));
      if (!(fin > debut)) { return; }
      rejeu = true;
      bouton.disabled = true;
      var moments = [];
      for (var i = 1; i <= nombre; i++) {
        moments.push(new Date(debut.getTime() + (fin.getTime() - debut.getTime()) * i / nombre));
      }
      Promise.all(moments.map(image)).then(function (images) {
        var k = 0;
        var pas = window.setInterval(function () {
          montrer(images[k]);
          k++;
          if (k >= images.length) {
            window.clearInterval(pas);
            rejeu = false;
            bouton.disabled = false;
          }
        }, dureeRejeu / nombre);
      });
    });
  }
  direct();
}());
