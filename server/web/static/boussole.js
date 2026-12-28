// « Cap à la boussole » (RG-NAV-90) : réglage de « Paramètres » gardé par ce
// navigateur Internet, lecture de la boussole du téléphone et choix de la
// source du cap (route du GPS ou boussole), comme SelectionCap de
// l'application (app/lib/reel/cap_boussole.dart).
(function () {
  "use strict";
  var CLE = "nautilink.capBoussole";
  var PASSAGE = 1, RETOUR = 1.5, APPRENTISSAGE = 3, ECART_GPS = 20, ECART_BOUSSOLE = 30;
  var FENETRE = 10000, DUREE_ECART = 30, PEREMPTION = 15000, DELAI_BOUSSOLE = 3000;
  // Téléphone déplacé (question ouverte) : en moins de 2 s, verticale tournée
  // de plus de 30° ou cap de plus de 60°.
  var DELAI_DEPLACEMENT = 2000, DEPLACEMENT_VERTICALE = 30, DEPLACEMENT_CAP = 60;

  function actif() {
    try { return window.localStorage.getItem(CLE) !== "0"; } catch (e) { return true; }
  }
  var caseReglage = typeof document !== "undefined" && document.getElementById("cap-boussole");
  if (caseReglage) {
    caseReglage.checked = actif();
    document.getElementById("reglage-boussole").hidden = false;
    caseReglage.addEventListener("change", function () {
      try { window.localStorage.setItem(CLE, caseReglage.checked ? "1" : "0"); } catch (e) { /* non gardé */ }
    });
  }

  function ecart(a, b) {
    var d = ((a - b) % 360 + 360) % 360;
    return d > 180 ? d - 360 : d;
  }
  function unite(v) {
    var n = Math.sqrt(v[0] * v[0] + v[1] * v[1] + v[2] * v[2]);
    return n ? [v[0] / n, v[1] / n, v[2] / n] : [0, 0, 0];
  }

  // Verticale et cap magnétique d'après l'orientation donnée par le
  // navigateur Internet (angles en degrés) ; la direction visée est le haut
  // du téléphone à plat, son dos quand il est debout.
  function verticale(beta, gamma) {
    var b = beta * Math.PI / 180, g = gamma * Math.PI / 180;
    return [-Math.cos(b) * Math.sin(g), Math.sin(b), Math.cos(b) * Math.cos(g)];
  }
  function capOrientation(alpha, beta, gamma) {
    var a = alpha * Math.PI / 180, b = beta * Math.PI / 180, g = gamma * Math.PI / 180;
    var y = 1 - Math.abs(verticale(beta, gamma)[0]), z = -1;
    var x1 = z * Math.sin(g), z1 = z * Math.cos(g);
    var y2 = y * Math.cos(b) - z1 * Math.sin(b);
    var est = x1 * Math.cos(a) - y2 * Math.sin(a), nord = x1 * Math.sin(a) + y2 * Math.cos(a);
    if (Math.abs(est) < 0.2 && Math.abs(nord) < 0.2) { return null; }
    return (Math.atan2(est, nord) * 180 / Math.PI + 360) % 360;
  }

  function selection() {
    var gpsVu = [], boussole = [], appris = 0, dernierAppris = null, surBoussole = true;
    var s = { ecart: null };
    function stable(t) {
      var routes = gpsVu.filter(function (g) { return t - g.t <= FENETRE && g.route !== null; });
      return routes.every(function (a, i) {
        return routes.slice(i + 1).every(function (b) { return Math.abs(ecart(a.route, b.route)) < ECART_GPS; });
      });
    }
    function oublier() { s.ecart = null; appris = 0; dernierAppris = null; }
    s.gps = function (t, v, route) {
      if (v === null || (gpsVu.length && t <= gpsVu[gpsVu.length - 1].t)) { return; }
      gpsVu.push({ t: t, v: v, route: route });
      while (gpsVu.length > 1 && t - gpsVu[1].t >= FENETRE) { gpsVu.shift(); }
    };
    s.boussole = function (t, cap, haut) {
      var avant = boussole.length ? boussole[boussole.length - 1] : null;
      if (avant && t <= avant.t) { return; }
      haut = unite(haut);
      if (avant && t - avant.t < 1000) {
        var k = Math.min(1, (t - avant.t) / 500);
        cap = (avant.cap + ecart(cap, avant.cap) * k + 360) % 360;
        haut = unite(haut.map(function (x, i) { return avant.haut[i] + (x - avant.haut[i]) * k; }));
      }
      var deplace = boussole.some(function (b) {
        if (t - b.t > DELAI_DEPLACEMENT) { return false; }
        var c = b.haut[0] * haut[0] + b.haut[1] * haut[1] + b.haut[2] * haut[2];
        return Math.acos(Math.max(-1, Math.min(1, c))) * 180 / Math.PI > DEPLACEMENT_VERTICALE ||
          Math.abs(ecart(cap, b.cap)) > DEPLACEMENT_CAP;
      });
      if (deplace) { oublier(); boussole = []; }
      boussole.push({ t: t, cap: cap, haut: haut });
      while (boussole.length > 1 && t - boussole[1].t >= FENETRE) { boussole.shift(); }
      var g = gpsVu.length ? gpsVu[gpsVu.length - 1] : null;
      if (!g || g.route === null || g.v <= APPRENTISSAGE || t - g.t > 3000 || t - gpsVu[0].t < 8000 || !stable(t)) {
        dernierAppris = null;
        return;
      }
      var dt = dernierAppris === null ? 0.1 : (t - dernierAppris) / 1000;
      dernierAppris = t;
      appris = Math.min(DUREE_ECART, appris + dt);
      var mesure = ecart(g.route, cap);
      s.ecart = s.ecart === null ? mesure : s.ecart + ecart(mesure, s.ecart) * Math.min(1, dt / appris);
    };
    function coherent(t, route) {
      if (!stable(t)) { return false; }
      var cap = boussole[boussole.length - 1].cap;
      if (s.ecart !== null) { return Math.abs(ecart(route, cap + s.ecart)) < ECART_BOUSSOLE; }
      var g = gpsVu.filter(function (x) { return t - x.t <= FENETRE && x.route !== null; })[0];
      if (!g) { return true; }
      var b = boussole.filter(function (x) { return x.t >= g.t; })[0] || boussole[boussole.length - 1];
      return Math.abs(ecart(ecart(route, g.route), ecart(cap, b.cap))) <= ECART_BOUSSOLE;
    }
    // Cap à afficher : { cap, mention : null, "compas" ou "brut" }.
    s.choisir = function (t, v, route) {
      var la = boussole.length > 0 && t - boussole[boussole.length - 1].t <= DELAI_BOUSSOLE;
      var recent = gpsVu.length > 0 && t - gpsVu[gpsVu.length - 1].t <= PEREMPTION;
      if (v === null || route === null || !recent || v < PASSAGE) {
        surBoussole = true;
      } else if (v > RETOUR) {
        surBoussole = false;
      } else if (!surBoussole && la && !coherent(t, route)) {
        surBoussole = true;
      }
      if (!surBoussole || !la) { return { cap: route, mention: null }; }
      return {
        cap: ((boussole[boussole.length - 1].cap + (s.ecart || 0)) % 360 + 360) % 360,
        mention: s.ecart === null ? "brut" : "compas"
      };
    };
    return s;
  }

  // Écoute de la boussole, tant que « Instruments » est ouvert. Appelée par
  // un toucher : l'iPhone demande alors son autorisation.
  var courant = null, prevenir = null, absolu = false;
  function orientation(ev) {
    var cap = null;
    if (typeof ev.beta !== "number" || typeof ev.gamma !== "number") { return; }
    if (typeof ev.webkitCompassHeading === "number") {
      cap = ev.webkitCompassHeading;
    } else if ((ev.type === "deviceorientationabsolute" || ev.absolute === true) && typeof ev.alpha === "number") {
      cap = capOrientation(ev.alpha, ev.beta, ev.gamma);
    }
    if (cap === null || !courant) { return; }
    courant.boussole(Date.now(), cap, verticale(ev.beta, ev.gamma));
    if (prevenir && Date.now() - absolu >= 200) { absolu = Date.now(); prevenir(); }
  }
  var outils = {
    selection: selection,
    capOrientation: capOrientation,
    actif: actif,
    demarrer: function (rappel) {
      if (!actif()) { return; }
      courant = selection();
      prevenir = rappel;
      var D = window.DeviceOrientationEvent;
      if (!D) { return; }
      var brancher = function () {
        if (!courant) { return; }
        window.addEventListener("deviceorientationabsolute", orientation);
        window.addEventListener("deviceorientation", orientation);
      };
      if (typeof D.requestPermission === "function") {
        D.requestPermission().then(function (r) { if (r === "granted") { brancher(); } }).catch(function () {});
      } else {
        brancher();
      }
    },
    arreter: function () {
      courant = null;
      prevenir = null;
      window.removeEventListener("deviceorientationabsolute", orientation);
      window.removeEventListener("deviceorientation", orientation);
    },
    gps: function (t, v, route) { if (courant) { courant.gps(t, v, route); } },
    choisir: function (t, v, route) {
      return courant ? courant.choisir(t, v, route) : { cap: route, mention: null };
    }
  };
  if (typeof window !== "undefined") { window.NautiBoussole = outils; }
}());
