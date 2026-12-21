// Carte publique « Couverture réseau » (RG-NAV-64, D-408) : fond
// OpenStreetMap et balisage OpenSeaMap, couverture de l'Arcep de l'opérateur
// choisi (dalles du serveur, zooms 5 à 13, agrandies au-delà) et trous de
// réseau vécus (RG-NAV-60). Pastilles à choix multiples (D-21dec26-09:02-641) :
// chaque opérateur choisi est dessiné dans sa couleur par un calque (voir
// calque()). Se déplace en glissant, au doigt ou à la souris,
// se zoome avec + et −, la molette ou deux doigts. Sans bibliothèque : les
// dalles sont des images placées par le script (la politique de sécurité de
// la page n'accepte pas de style écrit dans le document).
(function () {
  'use strict';
  var carte = document.getElementById('carte-couverture');
  if (!carte) return;
  var T = 256, ZMIN = 3, ZMAX = 16;
  var base = carte.dataset.base;
  var pastilles = [].slice.call(document.querySelectorAll('#choix-couverture .pastille-op'));
  var legendeTrous = document.getElementById('legende-trous');
  function choisis() {
    return pastilles.filter(function (p) { return p.getAttribute('aria-pressed') === 'true'; });
  }
  // Pastille choisie : remplie de la couleur de l'opérateur et marquée ✓.
  function peindre(p) {
    var oui = p.getAttribute('aria-pressed') === 'true';
    p.style.background = oui ? p.dataset.couleur : '';
    p.style.borderColor = p.dataset.couleur;
    p.style.color = oui ? p.dataset.texte : '';
    p.dataset.nom = p.dataset.nom || p.textContent;
    p.textContent = (oui ? '✓ ' : '') + p.dataset.nom;
  }
  pastilles.forEach(function (p) {
    peindre(p);
    p.addEventListener('click', function () {
      p.setAttribute('aria-pressed', p.getAttribute('aria-pressed') === 'true' ? 'false' : 'true');
      peindre(p);
      dessiner();
    });
  });

  // Coordonnées en pixels du monde entier au zoom z (Mercator).
  function projeter(lat, lon, z) {
    var monde = T * Math.pow(2, z);
    var s = Math.sin(Math.max(-85.05, Math.min(85.05, lat)) * Math.PI / 180);
    return [(lon + 180) / 360 * monde, (0.5 - Math.log((1 + s) / (1 - s)) / (4 * Math.PI)) * monde];
  }

  var zoom = Number(carte.dataset.zoom) || 6;
  var centre = projeter(Number(carte.dataset.latitude), Number(carte.dataset.longitude), zoom);
  var ici = null; // position du téléphone, [lat, lon]
  var cap = null; // route fond du GPS en degrés, quand le bateau avance
  var suivi = null; // watchPosition en cours

  var dalles = document.createElement('div');
  dalles.className = 'dalles';
  carte.appendChild(dalles);
  var boutons = document.createElement('div');
  boutons.className = 'zoom';
  function bouton(texte, titre, dz) {
    var b = document.createElement('button');
    b.type = 'button';
    b.className = 'secondaire';
    b.textContent = texte;
    b.title = titre;
    b.setAttribute('aria-label', titre);
    b.addEventListener('click', function () { zoomer(dz); });
    boutons.appendChild(b);
  }
  bouton('+', carte.dataset.zoomer, 1);
  bouton('−', carte.dataset.dezoomer, -1);
  carte.appendChild(boutons);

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
  var prevu = false;
  function planifier() {
    if (prevu) return;
    prevu = true;
    requestAnimationFrame(function () { prevu = false; if (!depart) dessiner(); });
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
  function poser(ctx, modele, x0, y0, largeur, hauteur) {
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
  function calque(op, couleur, x0, y0, largeur, hauteur) {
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
      poser(c, base + '/couverture/' + op + '/' + usage + '/{z}/{x}/{y}.png', x0, y0, largeur, hauteur);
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

  function dessiner() {
    var largeur = carte.clientWidth, hauteur = carte.clientHeight;
    var x0 = centre[0] - largeur / 2, y0 = centre[1] - hauteur / 2;
    dalles.style.transform = '';
    dalles.textContent = '';
    var l = [
      { modele: base + '/dalles/osm/{z}/{x}/{y}.png', max: 19 },
      { modele: base + '/dalles/seamark/{z}/{x}/{y}.png', max: 18 }
    ];
    var ch = choisis(), trous = false;
    ch.forEach(function (p) { if (p.dataset.op === 'trous') trous = true; });
    if (trous) l.push({ modele: base + '/couverture/trous/{z}/{x}/{y}.png', max: 16, classe: 'trous' });
    if (legendeTrous) legendeTrous.hidden = !trous;
    l.forEach(function (c, rang) {
      if (rang === 2) ajouterCalques();
      var z = Math.min(zoom, c.max);
      var cote = T * Math.pow(2, zoom - z), n = Math.pow(2, z);
      for (var ty = Math.floor(y0 / cote); ty * cote < y0 + hauteur; ty++) {
        if (ty < 0 || ty >= n) continue;
        for (var tx = Math.floor(x0 / cote); tx * cote < x0 + largeur; tx++) {
          var img = document.createElement('img');
          img.alt = '';
          img.decoding = 'async';
          if (c.classe) img.className = c.classe;
          img.style.left = Math.round(tx * cote - x0) + 'px';
          img.style.top = Math.round(ty * cote - y0) + 'px';
          img.style.width = img.style.height = cote + 'px';
          // Dalle absente (mer, zone sans donnée) : rien d'affiché.
          img.addEventListener('error', function () { this.style.visibility = 'hidden'; });
          img.src = c.modele.replace('{z}', z).replace('{x}', ((tx % n) + n) % n).replace('{y}', ty);
          dalles.appendChild(img);
        }
      }
    });
    if (l.length === 2) ajouterCalques();
    function ajouterCalques() {
      ch.forEach(function (p) {
        if (p.dataset.op !== 'trous') dalles.appendChild(calque(p.dataset.op, p.dataset.couleur, x0, y0, largeur, hauteur));
      });
    }
    legendePlein(ch);
    if (ici) {
      var p = projeter(ici[0], ici[1], zoom);
      var point = document.createElement('div');
      point.className = 'ici';
      point.style.left = Math.round(p[0] - x0) + 'px';
      point.style.top = Math.round(p[1] - y0) + 'px';
      dalles.appendChild(point);
      if (cap !== null) {
        var m = Math.hypot(carte.clientWidth, carte.clientHeight) * 2;
        var trait = document.createElement('div');
        trait.className = 'cap';
        trait.style.left = Math.round(p[0] - x0) + 'px';
        trait.style.top = Math.round(p[1] - y0) + 'px';
        trait.style.width = Math.round(m) + 'px';
        trait.style.transform = 'rotate(' + (cap - 90) + 'deg)';
        dalles.appendChild(trait);
      }
    }
  }

  // Petite légende des choix, en bas de la carte en plein écran.
  var legende = document.createElement('div');
  legende.className = 'legende-plein';
  legende.setAttribute('aria-label', carte.dataset.tLegende);
  carte.appendChild(legende);
  function legendePlein(ch) {
    legende.textContent = '';
    ch.forEach(function (p) {
      var e = document.createElement('span');
      var point = document.createElement('i');
      point.style.background = p.dataset.couleur;
      e.appendChild(point);
      e.appendChild(document.createTextNode(p.dataset.nom || p.textContent));
      legende.appendChild(e);
    });
    var h = document.createElement('span');
    h.textContent = (document.getElementById('legende-couverture') || {}).firstChild ? document.getElementById('legende-couverture').firstChild.textContent : '';
    legende.appendChild(h);
  }

  function zoomer(dz) {
    var z = Math.max(ZMIN, Math.min(ZMAX, zoom + dz));
    if (z === zoom) return;
    var k = Math.pow(2, z - zoom);
    centre = [centre[0] * k, centre[1] * k];
    zoom = z;
    dessiner();
  }

  // Glisser (souris, doigt) et pincer (deux doigts) : la carte suit le
  // geste, puis les dalles sont replacées à la fin.
  var doigts = {}, depart = null;
  var bouge = false, origine = null;
  function liste() { return Object.keys(doigts).map(function (k) { return doigts[k]; }); }
  function ecart(l) { return Math.hypot(l[0].x - l[1].x, l[0].y - l[1].y); }
  function milieu(l) {
    var x = 0, y = 0;
    l.forEach(function (p) { x += p.x; y += p.y; });
    return { x: x / l.length, y: y / l.length };
  }
  function commencer() {
    var l = liste();
    depart = l.length ? { m: milieu(l), e: l.length > 1 ? ecart(l) : 0, dx: 0, dy: 0, k: 1 } : null;
  }
  function finir() {
    if (!depart) return;
    centre = [centre[0] - depart.dx / depart.k, centre[1] - depart.dy / depart.k];
    var dz = depart.k > 1.4 ? 1 : depart.k < 0.7 ? -1 : 0;
    depart = null;
    if (dz) zoomer(dz); else dessiner();
  }
  carte.addEventListener('pointerdown', function (e) {
    if (e.target.closest('button')) return;
    finir();
    if (!liste().length) { bouge = false; origine = { x: e.clientX, y: e.clientY }; } else bouge = true;
    doigts[e.pointerId] = { x: e.clientX, y: e.clientY };
    carte.setPointerCapture(e.pointerId);
    carte.classList.add('glisse');
    commencer();
  });
  carte.addEventListener('pointermove', function (e) {
    if (!doigts[e.pointerId] || !depart) return;
    doigts[e.pointerId] = { x: e.clientX, y: e.clientY };
    if (origine && Math.hypot(e.clientX - origine.x, e.clientY - origine.y) > 6) bouge = true;
    var l = liste(), m = milieu(l);
    depart.dx = m.x - depart.m.x;
    depart.dy = m.y - depart.m.y;
    depart.k = l.length > 1 && depart.e > 0 ? ecart(l) / depart.e : 1;
    dalles.style.transform = 'translate(' + depart.dx + 'px,' + depart.dy + 'px) scale(' + depart.k + ')';
  });
  function lever(e) {
    if (!doigts[e.pointerId]) return;
    var pose = e.type === 'pointerup' && !bouge && liste().length === 1;
    finir();
    // Toucher la carte (sans glisser) : plein écran, et retour à la page.
    if (pose) basculer();
    delete doigts[e.pointerId];
    if (!liste().length) carte.classList.remove('glisse');
    commencer();
  }
  carte.addEventListener('pointerup', lever);
  carte.addEventListener('pointercancel', lever);
  // Molette : un cran de zoom au plus toutes les 300 ms (pavé tactile).
  var derniereMolette = 0;
  carte.addEventListener('wheel', function (e) {
    e.preventDefault();
    if (e.timeStamp - derniereMolette < 300 || !e.deltaY) return;
    derniereMolette = e.timeStamp;
    zoomer(e.deltaY < 0 ? 1 : -1);
  }, { passive: false });

  // Plein écran (RG-NAV-64) : « ← Retour » en haut à gauche, + et − à
  // droite, légende des choix en bas ; toucher la carte ou « Retour » ramène
  // à la page. « Ma position » ouvre aussi le plein écran et suit le GPS.
  var retour = document.createElement('button');
  retour.type = 'button';
  retour.className = 'secondaire retour';
  retour.textContent = '← ' + carte.dataset.retour;
  retour.hidden = true;
  carte.appendChild(retour);
  function ouvrir() {
    carte.classList.add('plein');
    document.body.classList.add('carte-pleine');
    retour.hidden = false;
    dessiner();
  }
  function fermer() {
    carte.classList.remove('plein');
    document.body.classList.remove('carte-pleine');
    retour.hidden = true;
    if (suivi !== null) navigator.geolocation.clearWatch(suivi);
    suivi = null;
    dessiner();
  }
  function basculer() { if (carte.classList.contains('plein')) fermer(); else ouvrir(); }
  retour.addEventListener('click', fermer);
  var maPosition = document.getElementById('ma-position');
  if (maPosition) {
    if (!navigator.geolocation) {
      maPosition.hidden = true;
    } else {
      maPosition.addEventListener('click', function () {
        ouvrir();
        if (suivi !== null) return;
        var premiere = true;
        suivi = navigator.geolocation.watchPosition(function (p) {
          ici = [p.coords.latitude, p.coords.longitude];
          var c = p.coords;
          cap = c.heading !== null && !isNaN(c.heading) && c.speed > 0.3 ? c.heading : null;
          if (premiere) { premiere = false; zoom = Math.max(zoom, 12); }
          centre = projeter(ici[0], ici[1], zoom);
          dessiner();
        }, function () {
          window.alert(carte.dataset.sansPosition);
          fermer();
        }, { enableHighAccuracy: true, timeout: 20000, maximumAge: 5000 });
      });
    }
  }
  window.addEventListener('resize', dessiner);
  dessiner();
})();
