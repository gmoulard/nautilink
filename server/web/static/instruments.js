// Écran « Instruments » de la page d'une navigation en cours, pour son
// navigateur (RG-NAV-73 à RG-NAV-75, D-20dec26-17:58-54) : un instrument à la
// fois, en boucle (« Rose & courbes », la rose et les courbes sur une seule
// page, D-20dec26-20:07-940 ; « Vitesse & cap » ; « Polaire en direct » ;
// « Carte », « Tangage & roulis », « Météo ») ; ligne du haut : retour, précédent, nom, suivant, mode nuit ;
// flèches gauche et droite du clavier ; glisser change d'instrument (depuis
// le bord seulement sur les courbes et sur « Carte ») ; toucher la rose ou
// les courbes les met en pleine page (nouveau toucher : retour). « Vitesse & cap » et
// « Carte » sont les écrans de static/conduite.js, « Polaire en direct » la
// page du même nom dans un cadre. Écran gardé allumé tant qu'il est ouvert.
(function () {
  "use strict";
  var ecran = document.getElementById("instruments");
  var bouton = document.getElementById("ouvrir-instruments");
  var outils = window.NautiInstruments || {};
  var F = outils.filtre;
  if (!ecran || !bouton || !F) { return; }
  var anglais = document.documentElement.lang === "en";
  var NS = "http://www.w3.org/2000/svg";
  var panneaux = Array.prototype.slice.call(ecran.querySelectorAll(".instrument"));
  var nom = document.getElementById("instrument-nom");
  var ALLURES = (ecran.getAttribute("data-allures") || "").split("|");
  var BORD = 24;

  // Dernier instrument regardé, gardé tant que l'onglet reste ouvert.
  var index = 0;
  try { index = Number(window.sessionStorage.getItem("instrument")) || 0; } catch (e) { /* le premier */ }
  if (index < 0 || index >= panneaux.length) { index = 0; }
  var ouvert = false, verrou = null;

  function el(n, attributs, parent) {
    var e = document.createElementNS(NS, n);
    Object.keys(attributs || {}).forEach(function (k) { e.setAttribute(k, attributs[k]); });
    if (parent) { parent.appendChild(e); }
    return e;
  }
  function deuxChiffres(n) { return ("0" + n).slice(-2); }
  function trois(r) { return ("00" + ((Math.round(r) % 360 + 360) % 360)).slice(-3); }
  function decimal(v) { var t = v.toFixed(1); return anglais ? t : t.replace(".", ","); }
  function ventPrevu() {
    var v = document.querySelector("#vent-donnees [data-direction]");
    return v ? Number(v.getAttribute("data-direction")) : null;
  }

  // Mesures du GPS : filtre « Réactif » commun, vitesse et route chaque
  // seconde depuis le début de la navigation (RG-NAV-67), sans rien jeter.
  var filtre = null, gps = null, suivi = null, horloge = null, debut = Date.now();
  var vitesses = [], routes = [];
  function pousser(t) {
    if (F.perime(filtre, t)) { return; }
    var v = F.noeuds(filtre), r = F.route(filtre);
    if (v !== null) { vitesses.push([t, v]); }
    if (r !== null) {
      if (!routes.length) {
        routes.push([t, r]);
      } else {
        var avant = routes[routes.length - 1][1];
        routes.push([t, avant + (((r - avant) % 360 + 540) % 360 - 180)]);
      }
    }
  }
  function demarrer() {
    filtre = F.nouveau();
    vitesses = [];
    routes = [];
    gps = null;
    if (window.NautiBoussole) { window.NautiBoussole.demarrer(function () {
      dessiner();
      if (panneaux[index].getAttribute("data-instrument") === "vitesse-cap" && outils.vitesse) { outils.vitesse.cap(); }
      if (panneaux[index].getAttribute("data-instrument") === "carte" && outils.carte) { outils.carte.cap(); }
    }); }
    var ms = F.mesures();
    debut = ms.length ? ms[0][0] : Date.now();
    var k = 0;
    for (var t = debut; t < Date.now(); t += 1000) {
      while (k < ms.length && ms[k][0] <= t) { recevoir(F.position(ms[k++])); }
      pousser(t);
    }
    while (k < ms.length) { recevoir(F.position(ms[k++])); }
    if (navigator.geolocation && window.isSecureContext !== false) {
      suivi = navigator.geolocation.watchPosition(recevoir, function () {}, { enableHighAccuracy: true, maximumAge: 0 });
    }
    horloge = window.setInterval(function () { pousser(Date.now()); dessiner(); dessinerAltitude(); }, 1000);
  }
  var altitudes = [];
  function altitudeLissee() {
    altitudes = altitudes.filter(function (a) { return Date.now() - a[0] <= 600000; });
    if (!altitudes.length) { return null; }
    var v = altitudes.map(function (a) { return a[1]; }).sort(function (a, b) { return a - b; });
    return (v[Math.floor((v.length - 1) / 2)] + v[Math.floor(v.length / 2)]) / 2;
  }
  function dessinerAltitude() {
    var h = altitudeLissee(), e = document.getElementById("barometre-altitude");
    if (e) { e.textContent = h === null ? "—" : Math.round(h) + " m"; }
  }
  function recevoir(p) {
    var c = p.coords || {};
    // RG-NAV-91 : altitude affichée sur le baromètre de « Météo ».
    if (typeof c.altitude === "number" && isFinite(c.altitude)) { altitudes.push([p.timestamp, c.altitude]); }
    if (typeof c.speed === "number" && c.speed >= 0) {
      gps = { t: p.timestamp, v: c.speed / (1852 / 3600), cap: typeof c.heading === "number" && c.heading >= 0 ? c.heading : null };
    }
    F.ajouter(filtre, p);
    if (window.NautiBoussole && !F.perime(filtre, p.timestamp)) {
      window.NautiBoussole.gps(p.timestamp, F.noeuds(filtre), F.route(filtre));
    }
  }
  function arreter() {
    if (window.NautiBoussole) { window.NautiBoussole.arreter(); }
    if (suivi !== null) { navigator.geolocation.clearWatch(suivi); suivi = null; }
    window.clearInterval(horloge);
  }

  // « Rose » (RG-NAV-74) : rose cap en haut, dessinée comme sur
  // l'application mobile (cercle de 174, lettres et degrés à 134, couronne à
  // 98). Graduations, degrés, lettres et vent tournent avec le cap ; la
  // couronne des allures est fixe.
  var rose = document.getElementById("rose");
  var orientation = 0, tours = [], tournantes = null, vent = null, texte = {};
  var POINTS = (ecran.getAttribute("data-points") || "N,E,S,W").split(",");
  function point(a, r) { var x = a * Math.PI / 180; return [r * Math.sin(x), -r * Math.cos(x)]; }
  function arc(r, a1, a2) {
    var p = point(a1, r), q = point(a2, r);
    return "M" + p[0].toFixed(2) + " " + p[1].toFixed(2) + " A" + r + " " + r + " 0 " + (a2 - a1 > 180 ? 1 : 0) + " 1 " + q[0].toFixed(2) + " " + q[1].toFixed(2);
  }
  function construireRose() {
    el("circle", { "class": "bord", r: 174 }, rose);
    el("path", { "class": "tribord jour-seulement", d: arc(98, 40, 160) }, rose);
    el("path", { "class": "babord", d: arc(98, 200, 320) }, rose);
    el("path", { "class": "arriere-bord jour-seulement", d: arc(98, 160, 200) }, rose);
    el("path", { "class": "arriere jour-seulement", d: arc(98, 160.4, 199.6) }, rose);
    el("path", { "class": "tribord-bord nuit-seulement", d: arc(93.5, 40, 160) }, rose);
    el("path", { "class": "tribord-bord nuit-seulement", d: arc(102.5, 40, 160) }, rose);
    el("path", { "class": "arriere-nuit nuit-seulement", d: arc(98, 160, 200) }, rose);
    [45, 60, 90, 110, 140, 160].forEach(function (a) {
      [[a, "limite tribord-limite"], [-a, "limite"]].forEach(function (x) {
        var p = point(x[0], 91), q = point(x[0], 105);
        el("line", { "class": x[1], x1: p[0], y1: p[1], x2: q[0], y2: q[1] }, rose);
      });
    });
    tournantes = el("g", {}, rose);
    for (var d = 0; d < 360; d += 10) {
      var p = point(d, 172), q = point(d, d % 30 === 0 ? 154 : 164);
      el("line", { "class": "graduation", x1: p[0], y1: p[1], x2: q[0], y2: q[1], "stroke-width": d % 30 === 0 ? 2 : 1 }, tournantes);
    }
    // Lettres (à la place de 0, 90, 180 et 270) et degrés : placés à chaque
    // dessin, droits ; rien sous le cap écrit en haut.
    for (d = 0; d < 360; d += 30) {
      var lettre = d % 90 === 0;
      var t = el("text", { "font-size": lettre ? 24 : 14, "class": lettre ? "lettre" : "degre" }, rose);
      t.textContent = lettre ? POINTS[d / 90] : d;
      tours.push([d, t]);
    }
    vent = el("g", { "class": "vent" }, rose);
    el("line", { x1: 0, y1: -128, x2: 0, y2: -114 }, vent);
    el("path", { d: "M0 -96 L12 -116 L-12 -116 Z" }, vent);
    el("path", { "class": "repere", d: "M0 -156 L10 -174 L-10 -174 Z" }, rose);
    texte.cap = el("text", { x: 0, y: -124, "font-size": 46, "class": "gras" }, rose);
    el("path", { "class": "coque", d: "M0 -92 C42 -66 56 -30 54 6 L48 70 C38 90 -38 90 -48 70 L-54 6 C-56 -30 -42 -66 0 -92 Z" }, rose);
    el("circle", { "class": "mat", cx: 0, cy: -62, r: 5 }, rose);
    // Mention « Compas » sous le cap, par-dessus la coque (RG-NAV-90).
    texte.fond = el("rect", { "class": "mention-fond", x: -40, y: -100, width: 80, height: 20, rx: 10 }, rose);
    texte.fond.style.display = "none";
    texte.mention = el("text", { x: 0, y: -90, "font-size": 13, "class": "gras mention-texte" }, rose);
    texte.allure = el("text", { x: 0, y: -40, "font-size": 16, "class": "gras" }, rose);
    texte.vitesse = el("text", { x: 0, y: 12, "font-size": 92, "class": "gras" }, rose);
    texte.unite = el("text", { x: 0, y: 64, "font-size": 15 }, rose);
    // « Vent » à gauche et « Rafale » à droite, aux coins hauts, hors du cercle.
    [["vent", -178, "debut"], ["rafale", 178, "fin"]].forEach(function (c) {
      var titre = el("text", { x: c[1], y: -168, "font-size": 17, "class": "gras coin-" + c[2] }, rose);
      titre.textContent = ecran.getAttribute("data-" + c[0]);
      texte[c[0]] = el("text", { x: c[1], y: -148, "font-size": 17, "class": "gras coin-" + c[2] }, rose);
    });
  }
  function nomAllure(angle) {
    var a = Math.abs(angle), bornes = [30, 45, 60, 110, 140, 160];
    for (var i = 0; i < bornes.length; i++) { if (a < bornes[i]) { return ALLURES[i] || ""; } }
    return ALLURES[6] || "";
  }
  function dessinerRose() {
    var maintenant = Date.now();
    var perime = F.perime(filtre, maintenant);
    var cap = perime ? null : F.route(filtre), noeuds = perime ? null : F.noeuds(filtre);
    var choisi = window.NautiBoussole ? window.NautiBoussole.choisir(maintenant, noeuds, cap) : { cap: cap, mention: null };
    cap = choisi.cap;
    var mention = choisi.mention ? ecran.getAttribute(choisi.mention === "brut" ? "data-compas-brut" : "data-compas") : "";
    if (cap !== null) { orientation = cap; }
    var d = ventPrevu();
    var recu = document.querySelector("#vent-donnees [data-direction]");
    [["vent", "data-force"], ["rafale", "data-rafales"]].forEach(function (c) {
      var n = recu && recu.getAttribute(c[1]);
      texte[c[0]].textContent = (n || "—") + " " + ecran.getAttribute("data-noeuds");
    });
    tournantes.setAttribute("transform", "rotate(" + (-orientation) + ")");
    tours.forEach(function (x) {
      var rel = ((x[0] - orientation) % 360 + 360) % 360, p = point(rel, 134);
      x[1].setAttribute("x", p[0].toFixed(2));
      x[1].setAttribute("y", p[1].toFixed(2));
      x[1].style.display = rel < 22 || rel > 338 ? "none" : "";
    });
    vent.style.display = d === null ? "none" : "";
    if (d !== null) { vent.setAttribute("transform", "rotate(" + (d - orientation) + ")"); }
    texte.cap.textContent = cap === null ? "—" : trois(cap);
    var v = noeuds === null ? "—" : decimal(noeuds * F.facteur());
    texte.vitesse.textContent = v;
    texte.vitesse.setAttribute("font-size", v.length > 3 ? Math.round(92 * 3 / v.length) : 92);
    texte.unite.textContent = F.unite();
    texte.mention.textContent = mention;
    texte.fond.style.display = mention ? "" : "none";
    if (mention) {
      var largeur = (texte.mention.getComputedTextLength ? texte.mention.getComputedTextLength() : mention.length * 7) + 14;
      texte.fond.setAttribute("width", largeur);
      texte.fond.setAttribute("x", -largeur / 2);
    }
    var allure = "";
    if (d !== null && cap !== null) {
      var e = ((d - cap) % 360 + 360) % 360;
      allure = nomAllure(e > 180 ? e - 360 : e);
    }
    texte.allure.textContent = allure;
    rose.setAttribute("aria-label", ecran.getAttribute("data-cap") + " " + texte.cap.textContent + (mention ? " " + mention : "") + ", " +
      ecran.getAttribute("data-vitesse") + " " + v + " " + F.unite() + (allure ? ", " + allure : ""));
  }

  // « Courbes » (RG-NAV-75) : vitesse ou cap, toute la navigation, sans
  // perte ; glisser, deux doigts, molette, double clic, « Direct ».
  var courbes = document.getElementById("courbes");
  var choixVitesse = document.getElementById("courbe-vitesse"), choixCap = document.getElementById("courbe-cap");
  var direct = document.getElementById("courbes-direct"), dureeTexte = document.getElementById("courbes-duree");
  var G = 40, D = 56, H = 8, B = 22, COUPURE = 15000, MINUTE = 60000;
  var DEPART = { vitesse: 2 * 3600000, cap: 10 * MINUTE };
  var vues = { vitesse: { fin: null, duree: DEPART.vitesse, bas: null, haut: null }, cap: { fin: null, duree: DEPART.cap, bas: null, haut: null } };
  var mode = "vitesse";
  try { if (window.sessionStorage.getItem("courbe") === "cap") { mode = "cap"; } } catch (e) { /* vitesse */ }
  function serie() { return mode === "cap" ? routes : vitesses; }
  function affichee(v) { return mode === "cap" ? v : v * F.facteur(); }
  function zone() {
    var w = courbes.clientWidth || 300, h = courbes.clientHeight || 200;
    return { g: G, d: Math.max(G + 1, w - D), h: H, b: Math.max(H + 1, h - B), w: w, ht: h };
  }
  function fenetre() {
    var v = vues[mode], maintenant = Date.now(), total = Math.max(MINUTE, maintenant - debut);
    v.duree = Math.max(MINUTE, Math.min(total, v.duree));
    var fin = v.fin === null ? maintenant : Math.min(maintenant, Math.max(debut + v.duree, v.fin));
    return [fin - v.duree, fin];
  }
  function echelle(f) {
    var v = vues[mode];
    if (v.bas !== null && v.haut !== null) { return [v.bas, v.haut]; }
    var mini = Infinity, maxi = -Infinity;
    serie().forEach(function (x) {
      if (x[0] < f[0] || x[0] > f[1]) { return; }
      var a = affichee(x[1]);
      if (a < mini) { mini = a; }
      if (a > maxi) { maxi = a; }
    });
    if (mode !== "cap") { return [0, isFinite(maxi) ? Math.max(1, maxi * 1.15) : 8]; }
    if (!isFinite(mini)) { var r = routes.length ? routes[routes.length - 1][1] : 0; return [r - 15, r + 15]; }
    var milieu = (mini + maxi) / 2, demi = Math.max(10, (maxi - mini) / 2 + 5);
    return [milieu - demi, milieu + demi];
  }
  function premierIndex(s, t) {
    var a = 0, b = s.length;
    while (a < b) { var m = (a + b) >> 1; if (s[m][0] < t) { a = m + 1; } else { b = m; } }
    return a;
  }
  // Colonne par colonne : première, plus basse et plus haute (dans l'ordre
  // où elles sont venues), dernière ; coupée sur un trou de plus de 15 s.
  function chemin(s, f, z, y) {
    var duree = f[1] - f[0], largeur = z.d - z.g, d = "", colonne = -1, leve = true, avant = null;
    var premiere, mini, maxi, derniere, iMini, iMaxi;
    function vider() {
      if (colonne < 0) { return; }
      var x = (z.g + colonne + 0.5).toFixed(1);
      [premiere, iMini <= iMaxi ? mini : maxi, iMini <= iMaxi ? maxi : mini, derniere].forEach(function (v) {
        d += (leve ? "M" : "L") + x + " " + y(v).toFixed(1);
        leve = false;
      });
    }
    for (var i = premierIndex(s, f[0] - COUPURE); i < s.length && s[i][0] <= f[1] + COUPURE; i++) {
      var t = s[i][0], v = affichee(s[i][1]);
      if (avant !== null && t - avant > COUPURE) { vider(); colonne = -1; leve = true; }
      avant = t;
      var c = Math.floor((t - f[0]) / duree * largeur);
      if (c !== colonne) {
        vider();
        colonne = c;
        premiere = mini = maxi = v;
        iMini = iMaxi = i;
      } else {
        if (v < mini) { mini = v; iMini = i; }
        if (v > maxi) { maxi = v; iMaxi = i; }
      }
      derniere = v;
    }
    vider();
    return d;
  }
  function texteDuree(ms) {
    if (ms >= 3600000) {
      var h = Math.round(ms / 360000) / 10;
      return (anglais ? String(h) : String(h).replace(".", ",")) + " h";
    }
    return Math.max(1, Math.round(ms / MINUTE)) + " min";
  }
  function dessinerCourbes() {
    var z = zone(), f = fenetre(), e = echelle(f), duree = f[1] - f[0];
    var x = function (t) { return z.g + (t - f[0]) / duree * (z.d - z.g); };
    var y = function (v) { return z.b - (v - e[0]) / (e[1] - e[0]) * (z.b - z.h); };
    courbes.setAttribute("viewBox", "0 0 " + z.w + " " + z.ht);
    while (courbes.firstChild) { courbes.removeChild(courbes.firstChild); }
    var etendue = e[1] - e[0];
    var pas = (mode === "cap" ? [5, 10, 15, 30, 45, 90] : [0.1, 0.2, 0.5, 1, 2, 5, 10, 20, 50]).filter(function (p) { return etendue / p <= 6; })[0] || 90;
    for (var v = Math.ceil(e[0] / pas) * pas; v <= e[1] + 1e-9; v += pas) {
      el("line", { "class": "grille", x1: z.g, x2: z.d, y1: y(v), y2: y(v) }, courbes);
      el("text", { x: z.g - 6, y: y(v), "text-anchor": "end" }, courbes).textContent =
        mode === "cap" ? trois(v) : (pas < 1 ? decimal(v) : String(Math.round(v)));
    }
    var minutes = duree / MINUTE;
    var pasM = [1, 2, 5, 10, 15, 20, 30, 60, 120, 180, 240, 360, 720].filter(function (p) { return minutes / p <= 7; })[0] || 720;
    var minuit = new Date(f[0]); minuit.setHours(0, 0, 0, 0);
    for (var m = Math.ceil((f[0] - minuit.getTime()) / MINUTE / pasM) * pasM; minuit.getTime() + m * MINUTE <= f[1]; m += pasM) {
      var t = minuit.getTime() + m * MINUTE, h = new Date(t);
      el("line", { "class": "grille", x1: x(t), x2: x(t), y1: z.h, y2: z.b }, courbes);
      el("text", { x: x(t), y: z.b + B / 2 + 2, "text-anchor": "middle" }, courbes).textContent = deuxChiffres(h.getHours()) + ":" + deuxChiffres(h.getMinutes());
    }
    var g = el("g", {}, courbes);
    var clip = el("clipPath", { id: "courbes-zone" }, courbes);
    el("rect", { x: z.g, y: z.h, width: z.d - z.g, height: z.b - z.h }, clip);
    g.setAttribute("clip-path", "url(#courbes-zone)");
    el("path", { "class": "ligne", d: chemin(serie(), f, z, y) }, g);
    var enDirect = vues[mode].fin === null, maintenant = Date.now();
    var perime = F.perime(filtre, maintenant);
    var filtree = perime ? null : (mode === "cap" ? F.route(filtre) : F.noeuds(filtre));
    var frais = gps && maintenant - gps.t <= 15000;
    var brute = !frais ? null : (mode === "cap" ? gps.cap : gps.v);
    function surCourbe(a) {
      if (a === null || mode !== "cap" || !routes.length) { return a === null ? null : affichee(a); }
      var r = routes[routes.length - 1][1];
      return r + (((a - r) % 360 + 540) % 360 - 180);
    }
    if (enDirect) {
      [[surCourbe(filtree), "barre", 46], [surCourbe(brute), "barre-gps", 23]].forEach(function (b) {
        if (b[0] === null) { return; }
        el("rect", { "class": b[1], x: z.d + 4, y: y(b[0]) - 2.5, width: b[2], height: 5 }, courbes);
      });
    }
    function ecrit(a) { return a === null ? "—" : (mode === "cap" ? trois(a) : decimal(affichee(a))); }
    document.getElementById("courbes-gps").textContent = "GPS " + ecrit(brute);
    document.getElementById("courbes-unite").textContent = mode === "cap" ? ecran.getAttribute("data-degres") : F.unite();
    document.getElementById("courbes-valeur").textContent = ecran.getAttribute(mode === "cap" ? "data-cap" : "data-vitesse") + " " + ecrit(filtree);
    var fin = new Date(f[1]);
    dureeTexte.textContent = enDirect
      ? ecran.getAttribute("data-affichees").replace("%s", texteDuree(duree))
      : ecran.getAttribute("data-affichees-avant").replace("%s", texteDuree(duree)).replace("%s", deuxChiffres(fin.getHours()) + ":" + deuxChiffres(fin.getMinutes()));
    direct.hidden = enDirect;
    choixVitesse.setAttribute("aria-pressed", String(mode === "vitesse"));
    choixCap.setAttribute("aria-pressed", String(mode === "cap"));
    choixVitesse.classList.toggle("secondaire", mode !== "vitesse");
    choixCap.classList.toggle("secondaire", mode !== "cap");
  }
  function choisir(m) {
    mode = m;
    try { window.sessionStorage.setItem("courbe", m); } catch (e) { /* choix de cette page */ }
    dessinerCourbes();
  }
  choixVitesse.addEventListener("click", function () { choisir("vitesse"); });
  choixCap.addEventListener("click", function () { choisir("cap"); });
  direct.addEventListener("click", function () { vues[mode].fin = null; dessinerCourbes(); });

  // Réglages au doigt et à la souris.
  var doigts = {}, bouge = 0, attenteClic = null;
  function points() { return Object.keys(doigts).map(function (k) { return doigts[k]; }); }
  function regler(avant, apres) {
    var v = vues[mode], z = zone(), f = fenetre(), e = echelle(f), maintenant = Date.now();
    if (apres.length === 1 && avant.length === 1) {
      var dx = apres[0].x - avant[0].x, dy = apres[0].y - avant[0].y;
      if (Math.abs(dx) * 2 >= Math.abs(dy)) {
        var fin = Math.max(debut + v.duree, f[1] - dx / (z.d - z.g) * v.duree);
        v.fin = fin < maintenant ? fin : null;
      } else {
        var ecart = dy / (z.b - z.h) * (e[1] - e[0]), b = e[0] + ecart, h = e[1] + ecart;
        if (mode !== "cap" && b < 0) { h -= b; b = 0; }
        v.bas = b;
        v.haut = h;
      }
    } else if (apres.length === 2 && avant.length === 2) {
      var ax = Math.abs(avant[0].x - avant[1].x), bx = Math.abs(apres[0].x - apres[1].x);
      var ay = Math.abs(avant[0].y - avant[1].y), by = Math.abs(apres[0].y - apres[1].y);
      if (ax > 30 && bx > 30) { v.duree = Math.max(MINUTE, Math.min(Math.max(MINUTE, maintenant - debut), v.duree * ax / bx)); }
      if (ay > 30 && by > 30) { zoomerEchelle(ay / by, e); }
    }
    dessinerCourbes();
  }
  function zoomerEchelle(facteur, e) {
    var v = vues[mode], milieu = (e[0] + e[1]) / 2, demi = Math.max(0.05, (e[1] - e[0]) / 2 * facteur), b = milieu - demi, h = milieu + demi;
    if (mode !== "cap" && b < 0) { h -= b; b = 0; }
    v.bas = b;
    v.haut = h;
  }
  courbes.addEventListener("pointerdown", function (ev) {
    courbes.setPointerCapture(ev.pointerId);
    doigts[ev.pointerId] = { x: ev.clientX, y: ev.clientY };
    bouge = 0;
  });
  courbes.addEventListener("pointermove", function (ev) {
    if (!doigts[ev.pointerId]) { return; }
    var avant = points();
    var p = doigts[ev.pointerId];
    bouge += Math.abs(ev.clientX - p.x) + Math.abs(ev.clientY - p.y);
    doigts[ev.pointerId] = { x: ev.clientX, y: ev.clientY };
    regler(avant, points());
  });
  ["pointerup", "pointercancel"].forEach(function (n) {
    courbes.addEventListener(n, function (ev) { delete doigts[ev.pointerId]; });
  });
  courbes.addEventListener("wheel", function (ev) {
    ev.preventDefault();
    var facteur = ev.deltaY > 0 ? 1.15 : 1 / 1.15, v = vues[mode];
    if (ev.shiftKey) {
      zoomerEchelle(facteur, echelle(fenetre()));
    } else {
      v.duree = Math.max(MINUTE, Math.min(Math.max(MINUTE, Date.now() - debut), v.duree * facteur));
    }
    dessinerCourbes();
  }, { passive: false });
  // Double clic : vue de départ ; clic simple, après le délai du double
  // clic et sans glissement : pleine page, ou retour.
  courbes.addEventListener("click", function () {
    if (bouge > 8) { return; }
    window.clearTimeout(attenteClic);
    attenteClic = window.setTimeout(function () { pleine("courbes"); }, 300);
  });
  courbes.addEventListener("dblclick", function () {
    window.clearTimeout(attenteClic);
    var v = vues[mode];
    v.fin = null;
    v.duree = DEPART[mode];
    v.bas = v.haut = null;
    dessinerCourbes();
  });

  // « Tangage & roulis » (RG-NAV-80) : horizon artificiel, angles en degrés
  // et courbe des 2 dernières minutes, d'après les capteurs de mouvement du
  // navigateur Internet, par rapport à la position à l'ouverture, comme sur
  // l'application mobile (anglesDepuisMesure) ;
  // « Capteur de mouvement indisponible » sans capteur (ordinateur).
  var tangage = ecran.querySelector("[data-instrument=tangage]");
  var horizon = document.getElementById("horizon");
  var tHisto = [], tLisse = null, tAttente = null, tIndispo = false, tEcoute = false, tDernier = 0;
  var tTextes = {};
  function construireHorizon() {
    ["babord", "tribord", "haut", "bas", "plat", "indispo", "max", "legende"].forEach(function (k) { tTextes[k] = tangage.getAttribute("data-" + k); });
    var clip = el("clipPath", { id: "horizon-clip" }, el("defs", {}, horizon));
    el("circle", { r: 140 }, clip);
    var g = el("g", { "clip-path": "url(#horizon-clip)" }, horizon);
    var mob = el("g", { id: "horizon-mobile" }, g);
    el("rect", { "class": "ciel", x: -400, y: -400, width: 800, height: 400 }, mob);
    el("rect", { "class": "mer", x: -400, y: 0, width: 800, height: 400 }, mob);
    el("line", { "class": "marque", x1: -400, x2: 400, y1: 0, y2: 0, "stroke-width": 2 }, mob);
    [-20, -10, 10, 20].forEach(function (a) {
      var d = a % 20 ? 20 : 34;
      el("line", { "class": "marque", x1: -d, x2: d, y1: a * 3, y2: a * 3, "stroke-width": 1.5 }, mob);
      var t = el("text", { "class": "marque-texte", x: d + 8, y: a * 3 }, mob);
      t.textContent = String(Math.abs(a));
    });
    el("circle", { "class": "horizon-bord", r: 140 }, horizon);
    for (var a = -90; a <= 90; a += 10) {
      el("line", { "class": "horizon-grad", x1: 0, x2: 0, y1: -140, y2: a % 30 ? -130 : -124, "stroke-width": 3, transform: "rotate(" + a + ")" }, horizon);
      var rad = a * Math.PI / 180;
      el("text", { "class": "horizon-chiffre", x: (153 * Math.sin(rad)).toFixed(1), y: (-153 * Math.cos(rad)).toFixed(1) }, horizon).textContent = String(a);
    }
    el("path", { "class": "horizon-repere", id: "horizon-repere", d: "M0 -140 l-8 14 h16 z" }, horizon);
    el("path", { "class": "avion-contour", d: "M-60 0 h40 m80 0 h-40 M0 -4 v8", fill: "none", "stroke-width": 8 }, horizon);
    el("path", { "class": "avion", d: "M-60 0 h40 m80 0 h-40 M0 -4 v8", fill: "none", "stroke-width": 4 }, horizon);
  }
  function cote(a, plus, moins) { return Math.abs(a) < 1 ? tTextes.plat : (a > 0 ? plus : moins); }
  function dessinerTangage() {
    var r = tLisse ? tLisse[0] : 0, p = tLisse ? tLisse[1] : 0;
    if (tIndispo) { r = 0; p = 0; }
    document.getElementById("horizon-mobile").setAttribute("transform", "rotate(" + (-r) + ") translate(0 " + (p * 3) + ")");
    document.getElementById("horizon-repere").setAttribute("transform", "rotate(" + Math.max(-90, Math.min(90, r)) + ")");
    document.getElementById("tangage-roulis").textContent = tIndispo ? "—" : Math.abs(Math.round(r)) + "°";
    document.getElementById("tangage-cote-roulis").textContent = tIndispo ? "" : cote(r, tTextes.tribord, tTextes.babord);
    document.getElementById("tangage-tangage").textContent = tIndispo ? "—" : Math.abs(Math.round(p)) + "°";
    document.getElementById("tangage-cote-tangage").textContent = tIndispo ? "" : cote(p, tTextes.haut, tTextes.bas);
    var maxi = 0, ampl = 10, maintenant = Date.now();
    tHisto = tHisto.filter(function (h) { return maintenant - h[0] <= 120000; });
    tHisto.forEach(function (h) { maxi = Math.max(maxi, Math.abs(h[1])); ampl = Math.max(ampl, Math.abs(h[1]), Math.abs(h[2])); });
    function pts(i) {
      return tHisto.map(function (h) { return (300 - (maintenant - h[0]) / 120000 * 300).toFixed(1) + "," + (50 - h[i] / ampl * 46).toFixed(1); }).join(" ");
    }
    document.getElementById("tangage-courbe-roulis").setAttribute("points", tIndispo ? "" : pts(1));
    document.getElementById("tangage-courbe-tangage").setAttribute("points", tIndispo ? "" : pts(2));
    document.getElementById("tangage-etat").textContent = tIndispo ? tTextes.indispo : tTextes.legende;
    document.getElementById("tangage-max").textContent = tIndispo ? "" : tTextes.max + " : " + Math.round(maxi) + "°";
  }
  function indisponible() { tIndispo = true; dessinerTangage(); }
  function armerTangage() {
    window.clearTimeout(tAttente);
    tAttente = window.setTimeout(indisponible, 3000);
  }
  // Verticale dans les axes du téléphone (x à droite, y en haut, z hors de
  // l'écran), d'après l'orientation donnée par le navigateur Internet.
  var tZero = [0, 0, 0], tDebut = null, tPes = null;
  function unite(v) { var n = Math.sqrt(v[0] * v[0] + v[1] * v[1] + v[2] * v[2]); return n ? [v[0] / n, v[1] / n, v[2] / n] : [0, 0, 0]; }
  function scalaire(a, b) { return a[0] * b[0] + a[1] * b[1] + a[2] * b[2]; }
  function angles(m, zero) {
    var u = unite(zero);
    var t = Math.abs(u[0]) > 0.5 && Math.abs(u[0]) > Math.abs(u[1]) ? [0, u[0] > 0 ? -1 : 1, 0] : [u[1] < -0.5 ? -1 : 1, 0, 0];
    var d = scalaire(t, u);
    var r = unite([t[0] - d * u[0], t[1] - d * u[1], t[2] - d * u[2]]);
    var f = [u[1] * r[2] - u[2] * r[1], u[2] * r[0] - u[0] * r[2], u[0] * r[1] - u[1] * r[0]];
    var haut = scalaire(m, u);
    return [Math.atan2(-scalaire(m, r), haut) * 180 / Math.PI, Math.atan2(scalaire(m, f), haut) * 180 / Math.PI];
  }
  function mouvement(ev) {
    if (typeof ev.beta !== "number" || typeof ev.gamma !== "number") { return; }
    var b = ev.beta * Math.PI / 180, g = ev.gamma * Math.PI / 180;
    var m = [-Math.cos(b) * Math.sin(g), Math.sin(b), Math.cos(b) * Math.cos(g)];
    tPes = tPes ? [tPes[0] + 0.2 * (m[0] - tPes[0]), tPes[1] + 0.2 * (m[1] - tPes[1]), tPes[2] + 0.2 * (m[2] - tPes[2])] : m;
    // La position de la première seconde devient le zéro (RG-NAV-80).
    if (tDebut === null) { tDebut = Date.now(); }
    if (Date.now() - tDebut < 1000) { tZero = [tZero[0] + m[0], tZero[1] + m[1], tZero[2] + m[2]]; }
    tLisse = angles(tPes, tZero);
    var t = Date.now();
    if (t - tDernier >= 200) { tHisto.push([t, tLisse[0], tLisse[1]]); tDernier = t; }
    tIndispo = false;
    armerTangage();
    dessinerTangage();
  }
  function ecouterTangage() {
    if (tEcoute) { return; }
    tEcoute = true;
    tIndispo = false;
    tZero = [0, 0, 0]; tDebut = null; tPes = null; tLisse = null; tHisto = [];
    if (!window.DeviceOrientationEvent) { indisponible(); return; }
    var demande = window.DeviceOrientationEvent.requestPermission;
    var brancher = function () { window.addEventListener("deviceorientation", mouvement); armerTangage(); };
    if (typeof demande === "function") {
      demande.call(window.DeviceOrientationEvent).then(function (r) { if (r === "granted") { brancher(); } else { indisponible(); } }).catch(indisponible);
    } else {
      brancher();
    }
  }
  function cesserTangage() {
    tEcoute = false;
    window.removeEventListener("deviceorientation", mouvement);
    window.clearTimeout(tAttente);
  }

  // « Météo » (RG-NAV-83) : pression (celle de la météo, le navigateur
  // Internet n'a pas de baromètre) avec sa tendance sur 3 heures, vent,
  // vagues, température de l'air ; rien d'inventé. Relevé à l'ouverture, puis toutes les 10 min.
  var meteo = ecran.querySelector("[data-instrument=meteo]");
  var mReleve = null, mEchec = false, mDemande = 0, mHorloge = null, mEnCours = false, mEssais = 0;
  // Dernier relevé gardé par le navigateur Internet, moins de 3 heures.
  var mCle = "meteo_instant";
  try {
    var garde = JSON.parse(window.localStorage.getItem(mCle));
    if (garde && Date.now() - Date.parse(garde.releveeLe) <= 3 * 3600000) { mReleve = garde; }
  } catch (e) { /* stockage indisponible */ }
  function virgule(v) { return anglais ? v.toFixed(1) : v.toFixed(1).replace(".", ","); }
  function dessinerMeteo() {
    var serie = (mReleve && mReleve.pressions) || [];
    var fin = serie.length ? serie[serie.length - 1] : null;
    var debut3h = fin && serie.filter(function (p) { return Math.abs(Date.parse(fin.heure) - Date.parse(p.heure) - 3 * 3600000) <= 600000; })[0];
    var tendance = document.getElementById("meteo-tendance"), texte = meteo.getAttribute("data-pression"), alerte = false;
    if (fin) {
      texte = meteo.getAttribute("data-tendance");
      if (debut3h) {
        var e = fin.pressionHpa - debut3h.pressionHpa, a = Math.abs(e);
        var nom = a < 1 ? "stable" : (e > 0 ? "hausse" : "baisse") + (a >= 4 ? "-rapide" : "");
        var fleche = a < 1 ? "→" : e > 0 ? (a >= 4 ? "↗↗" : "↗") : (a >= 4 ? "↘↘" : "↘");
        texte = fleche + " " + meteo.getAttribute("data-" + nom) + " · " + (e >= 0 ? "+" : "−") + virgule(a) + " hPa / 3 h";
        alerte = nom === "baisse-rapide";
      }
    }
    tendance.textContent = texte;
    tendance.classList.toggle("alerte", alerte);
    var p = fin ? fin.pressionHpa : null;
    document.getElementById("barometre-valeur").textContent = p === null ? "—" : virgule(p);
    var aiguille = document.getElementById("barometre-aiguille");
    aiguille.style.display = p === null ? "none" : "";
    if (p !== null) { aiguille.setAttribute("transform", "rotate(" + Math.max(-120, Math.min(120, (p - 1000) * 3)) + ")"); }
    var valeurs = serie.map(function (x) { return x.pressionHpa; });
    var bas = Math.min.apply(null, valeurs) - 0.5, haut = Math.max.apply(null, valeurs) + 0.5;
    document.getElementById("meteo-courbe").setAttribute("points", serie.map(function (x) {
      var px = 300 * Math.max(0, 1 - (Date.parse(fin.heure) - Date.parse(x.heure)) / (3 * 3600000));
      return px.toFixed(1) + "," + (72 - (x.pressionHpa - bas) / (haut - bas) * 64).toFixed(1);
    }).join(" "));
    document.getElementById("meteo-source").textContent = serie.length ? meteo.getAttribute("data-courbe") + " · " + meteo.getAttribute("data-source") : "";
    var r = mReleve || {};
    var sans = meteo.getAttribute("data-indisponible");
    function nombre(v) { return typeof v === "number" ? v : null; }
    // Une valeur, ou « indisponible » en petit.
    function poser(id, texte) {
      var e = document.getElementById(id);
      e.textContent = texte === null ? sans : texte;
      e.className = texte === null ? "sans" : "";
    }
    var air = nombre(r.temperatureAirCelsius), force = nombre(r.ventVitesseNoeuds), rafales = nombre(r.ventRafalesNoeuds);
    var direction = nombre(r.ventDirectionDegres), vagues = nombre(r.hauteurVaguesMetres);
    poser("meteo-air", air === null ? null : virgule(air) + "°");
    poser("meteo-eau", null);
    poser("meteo-vagues", vagues === null ? null : virgule(vagues) + " m");
    poser("meteo-vent", force === null ? null : String(Math.round(force)));
    document.getElementById("meteo-unite").hidden = force === null;
    document.getElementById("meteo-mer").textContent = vagues === null ? "" : JSON.parse(meteo.getAttribute("data-mers"))[r.etatMer] || "";
    meteo.querySelector(".vague").style.visibility = vagues === null ? "hidden" : "";
    document.getElementById("meteo-rafales").textContent = force === null ? "" :
      rafales === null ? meteo.getAttribute("data-sans-rafales") : meteo.getAttribute("data-rafales").replace("%s", Math.round(rafales));
    document.getElementById("meteo-direction").textContent = direction === null ? "" :
      Math.round(direction) + "° (" + meteo.getAttribute("data-cardinaux").split(",")[Math.round(direction / 22.5) % 16] + ")";
    var fleche = document.getElementById("meteo-fleche");
    fleche.style.display = direction === null ? "none" : "";
    if (direction !== null) { fleche.setAttribute("transform", "rotate(" + direction + ")"); }
    var modeles = [];
    function modele(m) { return m.replace("AROME", "Arome").replace("ARPEGE", "Arpège"); }
    if (r.modeleVent) { modeles.push(meteo.getAttribute("data-vent-modele").replace("%s", modele(r.modeleVent))); }
    if (r.modeleVagues) { modeles.push(meteo.getAttribute("data-vagues-modele").replace("%s", r.modeleVagues)); }
    if (r.heurePrevision) {
      var h = new Date(r.heurePrevision);
      modeles.push(meteo.getAttribute("data-prevision").replace("%s", h.getDate() + " " + meteo.getAttribute("data-mois").split(",")[h.getMonth()] + " " + deuxChiffres(h.getHours()) + ":" + deuxChiffres(h.getMinutes())));
    }
    document.getElementById("meteo-modeles").textContent = modeles.join(" · ");
    var note = [];
    if (mEchec) { note.push(meteo.getAttribute("data-echec")); }
    else if (!mReleve) { note.push(meteo.getAttribute("data-chargement")); }
    if (mReleve && (air !== null || force !== null || vagues !== null)) { note.push(meteo.getAttribute("data-releve").replace("%s", Math.max(0, Math.round((Date.now() - Date.parse(mReleve.releveeLe)) / 60000)))); }
    note.push(meteo.getAttribute("data-eau"));
    document.getElementById("meteo-note").textContent = note.join(" ");
  }
  function releverMeteo() {
    if (mEnCours || (!mEchec && mDemande && Date.now() - mDemande < 600000)) { dessinerMeteo(); return; }
    // Après un échec, trois reprises rapprochées, puis toutes les 30 s.
    function echec() {
      mEnCours = false; mEchec = true; dessinerMeteo();
      if (mEssais < 3) { mEssais++; window.setTimeout(releverMeteo, 5000); }
    }
    if (!navigator.geolocation || !window.fetch) { echec(); return; }
    mEnCours = true;
    navigator.geolocation.getCurrentPosition(function (p) {
      window.fetch(meteo.getAttribute("data-adresse") + "?latitude=" + p.coords.latitude + "&longitude=" + p.coords.longitude, { credentials: "same-origin" })
        .then(function (r) { if (!r.ok) { throw new Error(r.status); } return r.json(); })
        .then(function (r) {
          if (typeof r.temperatureAirCelsius !== "number" && typeof r.ventVitesseNoeuds !== "number" && typeof r.hauteurVaguesMetres !== "number" && !(r.pressions || []).length) { throw new Error("vide"); }
          mReleve = r; mEchec = false; mEnCours = false; mEssais = 0; mDemande = Date.now(); dessinerMeteo();
          try { window.localStorage.setItem(mCle, JSON.stringify(r)); } catch (e) { /* stockage indisponible */ }
        })
        .catch(echec);
    }, echec, { maximumAge: 600000, timeout: 30000 });
  }

  // Instruments : entrer, quitter, passer de l'un à l'autre.
  var cadre = ecran.querySelector("[data-instrument=polaire] iframe");
  function nuitDansLeCadre() {
    try { cadre.contentDocument.documentElement.classList.toggle("nuit", document.documentElement.classList.contains("nuit")); } catch (e) { /* cadre pas encore là */ }
  }
  cadre.addEventListener("load", nuitDansLeCadre);
  new window.MutationObserver(nuitDansLeCadre).observe(document.documentElement, { attributes: true, attributeFilter: ["class"] });
  var ecrans = { "vitesse-cap": outils.vitesse, carte: outils.carte };
  function dessiner() {
    var p = panneaux[index].getAttribute("data-instrument");
    if (p === "rose-courbes") { dessinerRose(); dessinerCourbes(); }
    if (p === "tangage") { dessinerTangage(); }
    if (p === "meteo") { dessinerMeteo(); }
  }
  // Nom entier, réduit quand la place manque (RG-NAV-73).
  function ajusterNom() {
    nom.style.fontSize = "";
    var taille = parseFloat(window.getComputedStyle(nom).fontSize);
    while (taille > 10 && nom.scrollWidth > nom.clientWidth) { nom.style.fontSize = --taille + "px"; }
  }
  window.addEventListener("resize", ajusterNom);

  function entrer() {
    // La météo est demandée dès « Instruments », avant d'arriver sur sa page.
    releverMeteo();
    var panneau = panneaux[index], quoi = panneau.getAttribute("data-instrument");
    panneau.hidden = false;
    nom.textContent = panneau.getAttribute("data-nom");
    ajusterNom();
    var e = ecrans[quoi];
    if (e) {
      e.ecran.classList.add("dans-instruments");
      e.ouvrir();
    }
    if (quoi === "tangage") { ecouterTangage(); }
    if (quoi === "meteo") { releverMeteo(); mHorloge = window.setInterval(releverMeteo, 30000); }
    if (quoi === "polaire" && !cadre.getAttribute("src")) { cadre.setAttribute("src", ecran.getAttribute("data-polaire")); }
    document.documentElement.style.overflow = "hidden";
    dessiner();
  }
  // Pleine page de la rose ou des courbes (RG-NAV-74, RG-NAV-75) : un
  // toucher l'ouvre, un autre la ferme.
  function pleine(quoi) {
    var avant = ecran.getAttribute("data-pleine");
    if (avant || !quoi) { ecran.removeAttribute("data-pleine"); } else { ecran.setAttribute("data-pleine", quoi); }
    dessiner();
  }
  function quitter() {
    window.clearTimeout(attenteClic);
    ecran.removeAttribute("data-pleine");
    var panneau = panneaux[index], e = ecrans[panneau.getAttribute("data-instrument")];
    panneau.hidden = true;
    if (panneau === tangage) { cesserTangage(); }
    window.clearInterval(mHorloge);
    if (e) {
      e.fermer();
      e.ecran.classList.remove("dans-instruments");
    }
  }
  function aller(pas) {
    if (!ouvert) { return; }
    quitter();
    index = ((index + pas) % panneaux.length + panneaux.length) % panneaux.length;
    try { window.sessionStorage.setItem("instrument", String(index)); } catch (e) { /* non gardé */ }
    entrer();
  }
  function garderAllume() {
    if (!ouvert || verrou || !navigator.wakeLock) { return; }
    navigator.wakeLock.request("screen").then(function (v) {
      verrou = v;
      v.addEventListener("release", function () { if (verrou === v) { verrou = null; } });
      if (!ouvert) { lacher(); }
    }).catch(function () {});
  }
  function lacher() { if (verrou) { var v = verrou; verrou = null; v.release().catch(function () {}); } }
  document.addEventListener("visibilitychange", function () { if (document.visibilityState === "visible") { garderAllume(); } });
  function ouvrir() {
    ouvert = true;
    ecran.hidden = false;
    demarrer();
    entrer();
    garderAllume();
    document.getElementById("instruments-retour").focus();
  }
  function fermer() {
    if (!ouvert) { return; }
    quitter();
    arreter();
    lacher();
    ouvert = false;
    ecran.hidden = true;
    document.documentElement.style.overflow = "";
    bouton.focus();
  }
  bouton.addEventListener("click", function (ev) { ev.preventDefault(); ouvrir(); });
  document.getElementById("instruments-retour").addEventListener("click", fermer);
  document.getElementById("instrument-precedent").addEventListener("click", function () { aller(-1); });
  document.getElementById("instrument-suivant").addEventListener("click", function () { aller(1); });
  // Toucher la rose : pleine page, ou retour (pas juste après un glissement).
  rose.addEventListener("click", function () {
    if (Date.now() - dernierGlisse > 400) { pleine("rose"); }
  });
  meteo.addEventListener("click", function () {
    if (Date.now() - dernierGlisse > 400) { aller(1); }
  });
  // Toucher « Tangage & roulis » : le suivant, comme sur l'application mobile.
  tangage.addEventListener("click", function () {
    if (Date.now() - dernierGlisse > 400) { aller(1); }
  });
  document.addEventListener("keydown", function (ev) {
    if (!ouvert || (ev.target.closest && ev.target.closest("input, select, textarea"))) { return; }
    if (ev.key === "Escape") { if (ecran.hasAttribute("data-pleine")) { pleine(); } else { fermer(); } } else if (ev.key === "ArrowLeft") { aller(-1); } else if (ev.key === "ArrowRight") { aller(1); }
  }, true);
  // Glisser : vers la gauche le suivant, vers la droite le précédent ; sur
  // les courbes et sur « Carte », seulement depuis le bord de l'écran.
  var glisse = null, posees = 0, dernierGlisse = 0;
  document.addEventListener("pointerdown", function (ev) {
    if (!ouvert) { return; }
    posees++;
    glisse = posees === 1 ? { x: ev.clientX, y: ev.clientY, courbes: !!(ev.target.closest && ev.target.closest("#courbes")) } : null;
  }, true);
  ["pointerup", "pointercancel"].forEach(function (n) {
    document.addEventListener(n, function (ev) {
      posees = Math.max(0, posees - 1);
      if (!ouvert || !glisse || n === "pointercancel" || ecran.hasAttribute("data-pleine")) { glisse = null; return; }
      var dx = ev.clientX - glisse.x, dy = ev.clientY - glisse.y, depart = glisse.x, bordSeul = glisse.courbes || panneaux[index].hasAttribute("data-bord");
      glisse = null;
      if (Math.abs(dx) < 60 || Math.abs(dx) < 2 * Math.abs(dy)) { return; }
      if (bordSeul && depart > BORD && depart < window.innerWidth - BORD) { return; }
      dernierGlisse = Date.now();
      aller(dx < 0 ? 1 : -1);
    }, true);
  });
  construireRose();
  construireHorizon();
}());
