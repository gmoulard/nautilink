// Dessins de « Vitesse & cap » du Web, les mêmes que ceux de l'application
// mobile (app/lib/screens/vitesse_cap_dessins.dart) : graphe de la vitesse
// avec ses petites barres, boussole avec la pointe de la route et la flèche
// du vent. Couleurs du jour et de la nuit (D-333, D-368).
(function () {
  'use strict';
  function couleurs(nuit) {
    var r = '#E00000';
    if (nuit) {
      return { bord: r, cadran: '#000', grad: 'rgba(224,0,0,.8)', lettres: r, aiguille: r, disque: '#000', ligne: r,
        aire: 'rgba(224,0,0,.18)', grille: 'rgba(224,0,0,.3)', axe: 'rgba(224,0,0,.7)', barreGps: '#000', bordGps: r,
        barreVit: r, fondBarre: '#000', vent: r };
    }
    var t = getComputedStyle(document.documentElement).getPropertyValue('--texte') || '#082B46';
    return { bord: '#13A6AD', cadran: '#F2F5F7', grad: '#2A3A48', lettres: '#082B46', aiguille: '#D94343', disque: '#fff',
      ligne: '#7EDDE4', aire: 'rgba(126,221,228,.2)', grille: 'rgba(8,43,70,.25)', axe: 'rgba(8,43,70,.8)',
      barreGps: '#F59E42', bordGps: '#C2560A', barreVit: '#0B7F86', fondBarre: 'transparent', vent: '#1A73E8', texte: t };
  }
  function preparer(canvas) {
    var d = window.devicePixelRatio || 1;
    var w = canvas.clientWidth, h = canvas.clientHeight;
    if (!w || !h) { return null; }
    if (canvas.width !== Math.round(w * d) || canvas.height !== Math.round(h * d)) {
      canvas.width = Math.round(w * d);
      canvas.height = Math.round(h * d);
    }
    var g = canvas.getContext('2d');
    g.setTransform(d, 0, 0, d, 0, 0);
    g.clearRect(0, 0, w, h);
    return { g: g, w: w, h: h };
  }
  function hhmm(t) {
    var d = new Date(t);
    return ('0' + d.getHours()).slice(-2) + ':' + ('0' + d.getMinutes()).slice(-2);
  }
  var PAS = [120, 60, 30, 15, 10, 5, 2, 1];
  // Heures rondes sous l'axe du temps : au moins 5, au plus 8 (D-345).
  function graduations(debut, fin) {
    var minutes = (fin - debut) / 60000;
    var pas = 1;
    for (var i = 0; i < PAS.length; i++) { if (minutes >= 5 * PAS[i]) { pas = PAS[i]; break; } }
    var d0 = new Date(debut);
    var premiere = new Date(d0.getFullYear(), d0.getMonth(), d0.getDate(), d0.getHours(), d0.getMinutes() - d0.getMinutes() % pas).getTime();
    var res = [];
    for (var t = premiere; t <= fin; t += pas * 60000) { if (t >= debut) { res.push(t); } }
    if (res.length < 9) { return res; }
    return res.filter(function (_, i) { return i % 2 === 0; });
  }
  function barre(g, c, x, y, l, e, gps, bordee) {
    g.fillStyle = gps ? c.barreGps : bordee ? c.fondBarre : c.barreVit;
    g.fillRect(x, y, l, e);
    g.strokeStyle = gps ? c.bordGps : c.barreVit;
    g.lineWidth = 1;
    g.strokeRect(x + .5, y + .5, l - 1, e - 1);
  }

  // o : { historique: [[ms, valeur]], debut, fin, barres: [{v, gps}], nuit, libelle(v) }
  function graphe(canvas, o) {
    var p = preparer(canvas);
    if (!p) { return; }
    var g = p.g, c = couleurs(o.nuit);
    var GAUCHE = 4, HAUT = 8, DROITE = 30, BAS = 20, LB = 46;
    var x0 = GAUCHE, x1 = p.w - DROITE, y0 = p.h - BAS;
    if (x1 <= x0 || y0 <= HAUT) { return; }
    var plus = 0;
    o.historique.forEach(function (q) { plus = Math.max(plus, q[1]); });
    o.barres.forEach(function (b) { plus = Math.max(plus, b.v); });
    var pas = o.unite === 'm/s' && plus <= 5 ? 1 : plus <= 12 ? 2 : plus <= 30 ? 5 : plus <= 80 ? 10 : 50;
    var maxi = Math.max(pas, Math.ceil((plus + 1) / pas) * pas);
    function y(v) { return y0 - v / maxi * (y0 - HAUT); }
    var debut = o.debut, duree = Math.max(60000, o.fin - debut);
    function x(t) { return x0 + (t - debut) / duree * (x1 - x0); }
    g.font = '12px sans-serif';
    g.textBaseline = 'middle';
    g.fillStyle = c.axe;
    g.strokeStyle = c.grille;
    g.lineWidth = 1;
    for (var v = 0; v <= maxi; v += pas) {
      g.beginPath(); g.moveTo(x0, y(v)); g.lineTo(x1, y(v)); g.stroke();
      g.textAlign = 'left'; g.fillText(String(v), x1 + 6, y(v));
    }
    g.setLineDash([2, 3]);
    g.textAlign = 'center';
    graduations(debut, debut + duree).forEach(function (t) {
      var xx = x(t);
      g.beginPath(); g.moveTo(xx, HAUT); g.lineTo(xx, y0); g.stroke();
    });
    g.setLineDash([]);
    graduations(debut, debut + duree).forEach(function (t) {
      g.fillText(hhmm(t), Math.min(Math.max(x(t), x0 + 16), x1 - 8), y0 + BAS / 2);
    });
    var pts = o.historique.map(function (q) { return [x(q[0]), y(q[1])]; });
    if (pts.length > 1) {
      g.beginPath();
      g.moveTo(pts[0][0], pts[0][1]);
      for (var i = 0; i < pts.length - 1; i++) {
        var p0 = pts[i > 0 ? i - 1 : i], p1 = pts[i], p2 = pts[i + 1], p3 = pts[i + 2 < pts.length ? i + 2 : i + 1];
        g.bezierCurveTo(p1[0] + (p2[0] - p0[0]) / 6, p1[1] + (p2[1] - p0[1]) / 6, p2[0] - (p3[0] - p1[0]) / 6, p2[1] - (p3[1] - p1[1]) / 6, p2[0], p2[1]);
      }
      g.strokeStyle = c.ligne; g.lineWidth = 2.5; g.lineJoin = 'round';
      g.stroke();
      g.lineTo(pts[pts.length - 1][0], y0); g.lineTo(pts[0][0], y0); g.closePath();
      g.fillStyle = c.aire; g.fill();
    }
    o.barres.forEach(function (b) {
      var l = b.gps ? LB / 2 : LB;
      barre(g, c, x1 - l, y(b.v) - 2.5, l, 5, b.gps, false);
    });
  }

  // o : { route (degrés ou null), vent (degrés ou null), nuit }
  function boussole(canvas, o) {
    var p = preparer(canvas);
    if (!p) { return; }
    var g = p.g, c = couleurs(o.nuit);
    var r = Math.min(p.w, p.h) / 2, k = r / 150, cx = p.w / 2, cy = p.h / 2;
    function pt(deg, ray) { var a = deg * Math.PI / 180; return [cx + Math.sin(a) * ray * k, cy - Math.cos(a) * ray * k]; }
    function disque(ray, plein, trait, ep) {
      g.beginPath(); g.arc(cx, cy, ray * k, 0, 2 * Math.PI);
      if (plein) { g.fillStyle = plein; g.fill(); }
      if (trait) { g.strokeStyle = trait; g.lineWidth = ep * k; g.stroke(); }
    }
    disque(143, c.cadran);
    disque(144.5, null, c.bord, 3);
    g.strokeStyle = c.grad;
    for (var a = 0; a < 360; a += 5) {
      var long = a % 10 === 0, d = pt(a, 142), e = pt(a, long ? 131 : 136);
      g.lineWidth = (long ? 1.6 : 1) * k;
      g.beginPath(); g.moveTo(d[0], d[1]); g.lineTo(e[0], e[1]); g.stroke();
    }
    g.textAlign = 'center'; g.textBaseline = 'middle';
    for (var a2 = 30; a2 < 360; a2 += 30) {
      if (a2 % 90 === 0) { continue; }
      var q = pt(a2, 120);
      g.font = (12 * k) + 'px sans-serif'; g.fillStyle = c.grad; g.fillText(String(a2), q[0], q[1]);
    }
    [['N', 0], ['E', 90], ['S', 180], ['W', 270]].forEach(function (l) {
      var q2 = pt(l[1], 118);
      g.font = '600 ' + (20 * k) + 'px serif'; g.fillStyle = c.lettres; g.fillText(l[0], q2[0], q2[1]);
    });
    if (o.route !== null) {
      var ar = o.route * Math.PI / 180, dx = Math.sin(ar), dy = -Math.cos(ar), cxr = Math.cos(ar), cyr = Math.sin(ar);
      var pointe = [cx + dx * 142 * k, cy + dy * 142 * k], base = [cx + dx * 92 * k, cy + dy * 92 * k];
      g.beginPath(); g.moveTo(pointe[0], pointe[1]);
      g.lineTo(base[0] + cxr * 10 * k, base[1] + cyr * 10 * k);
      g.lineTo(base[0] - cxr * 10 * k, base[1] - cyr * 10 * k);
      g.closePath(); g.fillStyle = c.aiguille; g.fill();
    }
    disque(96, c.disque);
    disque(96, null, c.bord, 3);
    if (o.vent !== null) {
      var av = o.vent * Math.PI / 180, vx = Math.sin(av), vy = -Math.cos(av), wx = Math.cos(av), wy = Math.sin(av);
      var qu = [cx + vx * 130 * k, cy + vy * 130 * k], ep = [cx + vx * 112 * k, cy + vy * 112 * k], po = [cx + vx * 100 * k, cy + vy * 100 * k];
      g.strokeStyle = c.vent; g.lineWidth = 5 * k; g.lineCap = 'round';
      g.beginPath(); g.moveTo(qu[0], qu[1]); g.lineTo(ep[0], ep[1]); g.stroke();
      g.beginPath(); g.moveTo(po[0], po[1]);
      g.lineTo(ep[0] + wx * 9 * k, ep[1] + wy * 9 * k); g.lineTo(ep[0] - wx * 9 * k, ep[1] - wy * 9 * k);
      g.closePath(); g.fillStyle = c.vent; g.fill();
    }
  }
  window.NLVitesse = { graphe: graphe, boussole: boussole, couleurs: couleurs, barre: barre };
}());
