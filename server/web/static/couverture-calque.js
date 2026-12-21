// Calque de la couverture d'un opérateur (RG-NAV-64, RG-NAV-65), partagé
// par la carte publique (couverture.js) et la carte de « Instruments »
// (conduite.js). window.nlCalqueCouverture(base, op, couleur, x0, y0,
// largeur, hauteur, zoom, rappel) rend un canvas de la taille de la carte ;
// rappel est appelé quand une dalle arrive, pour redessiner.
(function () {
  'use strict';
  var T = 256;
  var rappels = [];
  function planifier() { rappels.forEach(function (f) { f(); }); }
  // Calque d'un opérateur : les dalles de l'Arcep (une par usage) servent
  // de masque : tout pixel non transparent est « couvert ». Sur un canvas de
  // la taille de la carte, pour chaque usage, les dalles sont posées puis
  // recouvertes (« source-in ») de hachures fines dans la couleur de
  // l'opérateur : « \ » pour Internet, « / » pour appels et SMS, croisées
  // quand il y a les deux ; un voile léger (6,5 %) couvre l'union des deux.
  // Les hachures sont dessinées en pixels d'écran : même finesse à tout zoom.
  var images = {}; // dalles déjà chargées, par adresse
  function image(url) {
    if (!images[url]) {
      var i = new Image();
      i.ok = false;
      i.onload = function () { i.ok = true; planifier(); };
      i.onerror = function () { i.manque = true; };
      i.src = url;
      images[url] = i;
    }
    return images[url];
  }
  var PAS = 23; // 16 px entre deux traits (23 / √2)
  function hachures(ctx, couleur, sens) {
    var m = document.createElement('canvas');
    m.width = m.height = PAS;
    var c = m.getContext('2d');
    c.strokeStyle = couleur;
    c.globalAlpha = 0.33;
    c.lineWidth = 1.3;
    c.beginPath();
    for (var k = -1; k <= 1; k++) { // traits prolongés aux coins pour un motif continu
      if (sens === 'internet') { c.moveTo(k * PAS, 0); c.lineTo(k * PAS + PAS, PAS); }
      else { c.moveTo(k * PAS + PAS, 0); c.lineTo(k * PAS, PAS); }
    }
    c.stroke();
    return ctx.createPattern(m, 'repeat');
  }
  function poser(ctx, modele, x0, y0, largeur, hauteur, zoom) {
    var z = Math.min(zoom, 13);
    if (zoom < 5) return;
    var cote = T * Math.pow(2, zoom - z), n = Math.pow(2, z);
    for (var ty = Math.floor(y0 / cote); ty * cote < y0 + hauteur; ty++) {
      if (ty < 0 || ty >= n) continue;
      for (var tx = Math.floor(x0 / cote); tx * cote < x0 + largeur; tx++) {
        var i = image(modele.replace('{z}', z).replace('{x}', ((tx % n) + n) % n).replace('{y}', ty));
        if (i.ok) ctx.drawImage(i, Math.round(tx * cote - x0), Math.round(ty * cote - y0), cote, cote);
      }
    }
  }
  function calque(base, op, couleur, x0, y0, largeur, hauteur, zoom, rappel) {
    if (rappel && rappels.indexOf(rappel) < 0) rappels.push(rappel);
    var cv = document.createElement('canvas');
    cv.className = 'calque';
    cv.width = largeur;
    cv.height = hauteur;
    var ctx = cv.getContext('2d');
    var voile = document.createElement('canvas');
    voile.width = largeur;
    voile.height = hauteur;
    var cvl = voile.getContext('2d');
    ['internet', 'sms'].forEach(function (usage) {
      var t = document.createElement('canvas');
      t.width = largeur;
      t.height = hauteur;
      var c = t.getContext('2d');
      poser(c, base + '/couverture/' + op + '/' + usage + '/{z}/{x}/{y}.png', x0, y0, largeur, hauteur, zoom);
      cvl.drawImage(t, 0, 0);
      c.globalCompositeOperation = 'source-in';
      c.fillStyle = hachures(c, couleur, usage);
      c.fillRect(0, 0, largeur, hauteur);
      ctx.drawImage(t, 0, 0);
    });
    cvl.globalCompositeOperation = 'source-in';
    cvl.fillStyle = couleur;
    cvl.fillRect(0, 0, largeur, hauteur);
    ctx.globalAlpha = 0.065;
    ctx.globalCompositeOperation = 'destination-over';
    ctx.drawImage(voile, 0, 0);
    return cv;
  }

  window.nlCalqueCouverture = calque;
})();
