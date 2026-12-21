// « Polaire en direct » (RG-NAV-63, D-384) : pendant la navigation, relit
// l'image de la polaire toutes les 30 secondes ; « Rejouer » charge une
// suite d'images, du premier point au moment montré, et les fait défiler
// en 10 secondes, puis revient au direct. Images en SVG faites par le
// serveur, mises dans la page (pas de style en ligne : Content-Security-Policy).
// Sert aussi sur la page d'une navigation (zone [data-polaire-direct]) :
// polaire en direct pendant la navigation ; une fois terminée, « Rejouer la
// polaire » sur place, puis retour à la polaire de la navigation.
(function () {
  "use strict";
  var zone = document.querySelector("[data-polaire-direct]");
  var cadre = zone && zone.querySelector("div.polaire");
  var bouton = zone && zone.querySelector("[data-rejouer]");
  // « Info » (RG-NAV-71) : montre ou cache l'explication sous la polaire.
  var info = document.getElementById("info-polaire");
  var explication = document.getElementById("explication-polaire");
  if (info && explication) {
    info.addEventListener("click", function () {
      explication.hidden = !explication.hidden;
      info.setAttribute("aria-expanded", explication.hidden ? "false" : "true");
    });
  }
  if (!zone || !cadre || !window.fetch) { return; }
  var adresse = zone.getAttribute("data-adresse");
  var unite = zone.getAttribute("data-unite");
  var enCours = zone.getAttribute("data-encours") === "true";
  var nombre = parseInt(zone.getAttribute("data-images"), 10) || 40;
  var dureeRejeu = 10000;
  var rejeu = false;

  function image(moment) {
    var u = adresse + "?unite=" + encodeURIComponent(unite);
    // Choix « Forces » et « Voilure » de la page (RG-NAV-52).
    var q = new URLSearchParams(window.location.search);
    ["forces", "voilure"].forEach(function (c) { if (q.get(c)) { u += "&" + c + "=" + encodeURIComponent(q.get(c)); } });
    if (moment) { u += "&a=" + encodeURIComponent(moment.toISOString().replace(/\.\d+Z$/, "Z")); }
    return window.fetch(u, { credentials: "same-origin", cache: "no-store" }).then(function (r) {
      return r.status === 200 ? r.text() : null;
    }).catch(function () { return null; });
  }

  // [moment] : image du rejeu, avec les points locaux jusqu'à ce moment.
  function montrer(svg, moment) {
    if (svg) { cadre.innerHTML = svg; }
    if (!rejeu) { dessinerLocaux(); } else if (moment) { dessinerLocaux(moment.getTime()); }
  }

  // Points de la géolocalisation du navigateur Internet (RG-NAV-63,
  // TODO-6.94) : vitesse et route environ chaque seconde, lissées comme
  // « Vitesse & cap » ; toutes les
  // 5 secondes, moteur arrêté et vent connu, un point avec le vent du
  // moment. Gardés dans le navigateur Internet pour cette navigation,
  // jamais envoyés. Écran gardé allumé tant que la page est ouverte.
  var locaux = [];
  var cle = "nautilink.polaire." + zone.getAttribute("data-id");
  var vent = parseFloat(zone.getAttribute("data-vent")) || 0;
  var directionVent = parseFloat(zone.getAttribute("data-direction")) || 0;
  var avecLocaux = enCours && zone.getAttribute("data-locaux") === "true" && zone.getAttribute("data-moteur") !== "true" &&
    vent > 0 && navigator.geolocation && window.isSecureContext !== false;
  var NS = "http://www.w3.org/2000/svg";
  // Navigation terminée : les points gardés par le navigateur Internet
  // sont effacés (jamais envoyés, RG-NAV-63).
  if (!enCours) {
    try { window.localStorage.removeItem(cle); } catch (e) { /* rien à effacer */ }
  }

  function valeur(q) { return unite === "pourcentage" ? q.v / q.w * 100 : q.v; }

  // Échelle ronde au-dessus de la plus grande valeur, quand l'image du
  // serveur n'en a pas encore (cercle vide, aucun point reçu).
  function echelleLocale(vus) {
    var max = Math.max.apply(null, vus.map(valeur));
    var pas = unite === "pourcentage" ? 20 : max <= 4 ? 1 : max <= 10 ? 2 : 5;
    return Math.max(pas, Math.ceil(max * 1.1 / pas) * pas);
  }

  // [jusqua] : rejeu, points locaux jusqu'à ce moment seulement.
  function dessinerLocaux(jusqua) {
    var svg = cadre.querySelector("svg");
    var vus = jusqua ? locaux.filter(function (q) { return q.h <= jusqua; }) : locaux;
    if (!svg || !vus.length || !svg.hasAttribute("data-rayon")) { return; }
    var echelle = parseFloat(svg.getAttribute("data-echelle"));
    if (!(echelle > 0)) { echelle = echelleLocale(vus); }
    var cx = parseFloat(svg.getAttribute("data-cx")), cy = parseFloat(svg.getAttribute("data-cy")), rayon = parseFloat(svg.getAttribute("data-rayon"));
    var g = document.createElementNS(NS, "g");
    g.setAttribute("class", "locaux");
    var maintenant = jusqua || Date.now();
    vus.forEach(function (q, i) {
      var v = valeur(q);
      var r = Math.min(v, echelle) / echelle * rayon, a = q.a * Math.PI / 180;
      var c = document.createElementNS(NS, "circle");
      c.setAttribute("cx", (cx + (q.t ? 1 : -1) * r * Math.sin(a)).toFixed(1));
      c.setAttribute("cy", (cy - r * Math.cos(a)).toFixed(1));
      var dernier = i === vus.length - 1;
      c.setAttribute("r", dernier ? "7" : "4");
      c.setAttribute("fill", dernier ? "#ec4647" : "#0E2A47");
      c.setAttribute("fill-opacity", dernier ? "1" : Math.max(0.1, 0.85 - (maintenant - q.h) / 600000 * 0.75).toFixed(2));
      g.appendChild(c);
    });
    svg.appendChild(g);
  }

  if (avecLocaux) {
    var tau = 3; // « Réactif » seul
    var nord = null, est = null, heure = null;
    var journal = window.NautiJournal, id = zone.getAttribute("data-id");
    var filtrer = function (p) {
      var c = p.coords;
      if (c.accuracy > 20 || typeof c.speed !== "number" || c.speed < 0 || (heure !== null && p.timestamp <= heure)) { return; }
      var rad = (typeof c.heading === "number" && c.heading >= 0 ? c.heading : 0) * Math.PI / 180;
      var vn = c.speed * Math.cos(rad), ve = c.speed * Math.sin(rad);
      if (nord === null) { nord = vn; est = ve; } else {
        var k = 1 - Math.exp(-(p.timestamp - heure) / 1000 / tau);
        nord += k * (vn - nord);
        est += k * (ve - est);
      }
      heure = p.timestamp;
    };
    var pointA = function (t) {
      if (heure === null || t - heure > 15000) { return; }
      var noeuds = Math.sqrt(nord * nord + est * est) / (1852 / 3600);
      if (noeuds < 0.5) { return; }
      var route = (Math.atan2(est, nord) * 180 / Math.PI + 360) % 360;
      var angle = ((directionVent - route) % 360 + 360) % 360;
      if (angle > 180) { angle -= 360; }
      locaux.push({ h: t, a: Math.abs(angle), t: angle > 0, v: noeuds, w: vent });
    };
    // Points refaits avec toutes les positions de la navigation (RG-NAV-67,
    // static/journal-gps.js), toutes les 5 secondes, avec le vent du moment ;
    // sans journal, ceux gardés par cette page.
    var ms = journal ? journal.mesures(id) : [];
    if (ms.length) {
      var n = 0;
      for (var t = ms[0][0]; t < Date.now(); t += 5000) {
        while (n < ms.length && ms[n][0] <= t) { filtrer(journal.position(ms[n++])); }
        pointA(t);
      }
      while (n < ms.length) { filtrer(journal.position(ms[n++])); }
    } else {
      try { locaux = JSON.parse(window.localStorage.getItem(cle) || "[]") || []; } catch (e) { locaux = []; }
    }
    navigator.geolocation.watchPosition(function (p) {
      if (journal) { journal.ajouter(id, p); }
      filtrer(p);
    }, function () {}, { enableHighAccuracy: true, maximumAge: 0 });
    window.setInterval(function () {
      var avant = locaux.length;
      pointA(Date.now());
      if (locaux.length === avant) { return; }
      try { window.localStorage.setItem(cle, JSON.stringify(locaux)); } catch (e) { /* gardés pour cette page */ }
      if (!rejeu) { cadre.querySelectorAll("g.locaux").forEach(function (x) { x.remove(); }); dessinerLocaux(); }
    }, 5000);
    if (navigator.wakeLock) {
      var garder = function () { navigator.wakeLock.request("screen").catch(function () {}); };
      garder();
      document.addEventListener("visibilitychange", function () { if (document.visibilityState === "visible") { garder(); } });
    }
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
      var avant = cadre.innerHTML;
      var moments = [];
      for (var i = 1; i <= nombre; i++) {
        moments.push(new Date(debut.getTime() + (fin.getTime() - debut.getTime()) * i / nombre));
      }
      Promise.all(moments.map(image)).then(function (images) {
        var k = 0;
        var pas = window.setInterval(function () {
          montrer(images[k], moments[k]);
          k++;
          if (k >= images.length) {
            window.clearInterval(pas);
            // Navigation terminée : retour à la polaire montrée avant.
            if (!enCours) { cadre.innerHTML = avant; }
            rejeu = false;
            bouton.disabled = false;
          }
        }, dureeRejeu / nombre);
      });
    });
  }
  dessinerLocaux();
  direct();
}());
