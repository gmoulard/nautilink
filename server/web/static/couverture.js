// Carte publique « Couverture réseau » (RG-NAV-64, D-408) : fond
// OpenStreetMap et balisage OpenSeaMap, couverture de l'Arcep de l'opérateur
// choisi (dalles du serveur, zooms 5 à 13, agrandies au-delà) et trous de
// réseau vécus (RG-NAV-60). Se déplace en glissant, au doigt ou à la souris,
// se zoome avec + et −, la molette ou deux doigts. Sans bibliothèque : les
// dalles sont des images placées par le script (la politique de sécurité de
// la page n'accepte pas de style écrit dans le document).
(function () {
  'use strict';
  var carte = document.getElementById('carte-couverture');
  if (!carte) return;
  var T = 256, ZMIN = 3, ZMAX = 16;
  var base = carte.dataset.base;
  var choixOperateur = document.getElementById('operateur');
  var choixUsage = document.getElementById('usage');
  var choixTrous = document.getElementById('trous');
  var legendeCouv = document.getElementById('legende-couverture');
  var legendeTrous = document.getElementById('legende-trous');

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

  function couches() {
    var l = [
      { modele: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png', max: 19 },
      { modele: 'https://tiles.openseamap.org/seamark/{z}/{x}/{y}.png', max: 18 }
    ];
    var op = choixOperateur ? choixOperateur.value : '';
    if (op) {
      l.push({ modele: base + '/couverture/' + op + '/' + choixUsage.value + '/{z}/{x}/{y}.png', min: 5, max: 13, classe: 'couv' });
    }
    if (choixTrous && choixTrous.checked) {
      l.push({ modele: base + '/couverture/trous/{z}/{x}/{y}.png', max: 16, classe: 'trous' });
    }
    if (legendeCouv) legendeCouv.hidden = !op;
    if (legendeTrous) legendeTrous.hidden = !(choixTrous && choixTrous.checked);
    return l;
  }

  function dessiner() {
    var largeur = carte.clientWidth, hauteur = carte.clientHeight;
    var x0 = centre[0] - largeur / 2, y0 = centre[1] - hauteur / 2;
    dalles.style.transform = '';
    dalles.textContent = '';
    couches().forEach(function (c) {
      if (c.min && zoom < c.min) return;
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
    if (ici) {
      var p = projeter(ici[0], ici[1], zoom);
      var point = document.createElement('div');
      point.className = 'ici';
      point.style.left = Math.round(p[0] - x0) + 'px';
      point.style.top = Math.round(p[1] - y0) + 'px';
      dalles.appendChild(point);
      if (cap !== null) {
        var m = 3704 / (156543.03 * Math.cos(ici[0] * Math.PI / 180) / Math.pow(2, zoom));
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
  var info = document.getElementById('point-info');
  var demande = 0;
  function decrire(lat, lon) {
    if (!info) return;
    var d = carte.dataset, n = ++demande;
    info.textContent = d.tCoord + ' : ' + lat.toFixed(5) + ', ' + lon.toFixed(5);
    fetch(base + '/couverture/point?latitude=' + lat + '&longitude=' + lon)
      .then(function (r) { if (!r.ok) throw new Error(); return r.json(); })
      .then(function (j) {
        if (n !== demande) return;
        var ul = document.createElement('ul');
        j.reseaux.forEach(function (o) {
          var li = document.createElement('li');
          li.textContent = o.nom + ' — ' + d.tInternet + ' : ' + d[o.internet] + ' · ' + d.tSms + ' : ' + d[o.appelsSms];
          ul.appendChild(li);
        });
        if (!j.reseaux.length) {
          var p = document.createElement('div');
          p.textContent = d.tAucun;
          info.appendChild(p);
        } else info.appendChild(ul);
      })
      .catch(function () { if (n === demande) info.appendChild(document.createTextNode(' — ' + d.tErreur)); });
  }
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
    if (pose) {
      var r = carte.getBoundingClientRect();
      var wx = centre[0] - carte.clientWidth / 2 + (e.clientX - r.left);
      var wy = centre[1] - carte.clientHeight / 2 + (e.clientY - r.top);
      var monde = T * Math.pow(2, zoom);
      var lon = wx / monde * 360 - 180;
      var lat = Math.atan(Math.sinh(Math.PI * (1 - 2 * wy / monde))) * 180 / Math.PI;
      ici = [lat, lon];
      dessiner();
      decrire(lat, lon);
    }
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

  [choixOperateur, choixUsage, choixTrous].forEach(function (c) {
    if (c) c.addEventListener('change', dessiner);
  });
  var maPosition = document.getElementById('ma-position');
  if (maPosition) {
    if (!navigator.geolocation) {
      maPosition.hidden = true;
    } else {
      var retour = document.createElement('button');
      retour.type = 'button';
      retour.className = 'secondaire retour';
      retour.textContent = '← ' + carte.dataset.retour;
      retour.hidden = true;
      carte.appendChild(retour);
      function fermer() {
        carte.classList.remove('plein');
        document.body.classList.remove('carte-pleine');
        retour.hidden = true;
        if (suivi !== null) navigator.geolocation.clearWatch(suivi);
        suivi = null;
        dessiner();
      }
      retour.addEventListener('click', fermer);
      maPosition.addEventListener('click', function () {
        carte.classList.add('plein');
        document.body.classList.add('carte-pleine');
        retour.hidden = false;
        dessiner();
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
