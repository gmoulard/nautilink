// Mignon (RG-NAV-77) : un petit personnage de 8 × 12 mm se balade sur la page
// en contournant les boutons ; un toucher passe au suivant. Un par minute,
// d'après l'heure, le même au même moment que sur le téléphone.
(function () {
  "use strict";
  // Cadre dans une autre page (« Polaire en direct » dans « Instruments ») :
  // le mignon de la page qui l'entoure suffit.
  if (window.top !== window) { return; }

  var NOMS = ["poulpe", "hippocampe", "sousmarin", "poisson", "baleine", "tortue", "calamar",
    "crevette", "oursin", "crabe", "kitesurf", "planche", "voilier", "plongeur"];
  var BOUTONS = "button, a[href], input, select, textarea, label, summary, [role=button]";
  var MARGE = 6;
  var dossier = document.currentScript.src.replace(/mignon\.js.*$/, "mignons/");
  var calme = window.matchMedia("(prefers-reduced-motion: reduce)");
  // Sur un écran tactile, le pixel CSS est plus petit qu'un 96e de pouce.
  var tactile = window.matchMedia("(pointer: coarse)").matches;
  var largeur = 4 * (tactile ? 12.6 : 2 * 96 / 25.4);
  var hauteur = largeur * 1.5;

  var zone = document.createElement("div");
  zone.className = "mignon";
  zone.setAttribute("aria-hidden", "true");
  var image = document.createElement("img");
  image.alt = "";
  zone.appendChild(image);
  zone.style.width = (largeur + 2 * MARGE) + "px";
  zone.style.height = (hauteur + 2 * MARGE) + "px";
  zone.hidden = true;
  document.body.appendChild(zone);

  var x = null, y = null, angle = Math.random() * 2 * Math.PI, pause = 0, tic = 0;
  var boutons = [], decalage = 0, minute = Math.floor(Date.now() / 60000);

  function montrer() {
    var nom = NOMS[(minute + decalage) % NOMS.length];
    if (image.getAttribute("data-nom") !== nom) {
      image.setAttribute("data-nom", nom);
      image.src = dossier + nom + ".svg";
    }
  }

  // Boutons visibles, dans les coordonnées de la fenêtre.
  function relever(doc, dx, dy, liste) {
    var surfaceMax = window.innerWidth * window.innerHeight * 0.35;
    Array.prototype.forEach.call(doc.querySelectorAll(BOUTONS), function (e) {
      var r = e.getBoundingClientRect();
      if (!r.width || !r.height || r.width * r.height > surfaceMax) { return; }
      // Caché sous un écran plein (instrument, carte) : ignoré.
      var dessus = doc.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
      if (!dessus || (dessus !== e && dessus !== zone && !e.contains(dessus) && !dessus.contains(e))) { return; }
      liste.push({ g: r.left + dx, h: r.top + dy, d: r.right + dx, b: r.bottom + dy });
    });
    Array.prototype.forEach.call(doc.querySelectorAll("iframe"), function (f) {
      var r = f.getBoundingClientRect();
      try {
        if (r.width && f.contentDocument) { relever(f.contentDocument, dx + r.left, dy + r.top, liste); }
      } catch (e) { /* autre origine */ }
    });
    return liste;
  }

  function libre(px, py) {
    var g = px - MARGE, h = py - MARGE, d = px + largeur + MARGE, b = py + hauteur + MARGE;
    if (g < 0 || h < 0 || d > document.documentElement.clientWidth || b > window.innerHeight) { return false; }
    return !boutons.some(function (r) { return g < r.d && d > r.g && h < r.b && b > r.h; });
  }

  function placeLibre() {
    var l = document.documentElement.clientWidth - largeur, h = window.innerHeight - hauteur;
    for (var i = 0; i < 200; i++) {
      var px = Math.random() * l, py = Math.random() * h;
      if (libre(px, py)) { return [px, py]; }
    }
    return null;
  }

  function avancer() {
    if (document.hidden) { return; }
    if (tic++ % 4 === 0) { boutons = relever(document, 0, 0, []); }
    var m = Math.floor(Date.now() / 60000);
    if (m !== minute) { minute = m; decalage = 0; }
    montrer();
    if (x === null || !libre(x, y)) {
      var p = placeLibre();
      zone.hidden = !p;
      if (!p) { x = null; return; }
      x = p[0]; y = p[1];
    } else if (!calme.matches) {
      if (pause > 0) {
        pause--;
      } else {
        angle += (Math.random() - 0.5) * 0.5;
        var vx = Math.cos(angle) * 1.3, vy = Math.sin(angle) * 1.3;
        if (libre(x + vx, y + vy)) { x += vx; y += vy; }
        else if (libre(x - vx, y + vy)) { angle = Math.PI - angle; x -= vx; y += vy; }
        else if (libre(x + vx, y - vy)) { angle = -angle; x += vx; y -= vy; }
        else { angle += Math.PI; }
        if (Math.random() < 0.015) { pause = 10 + Math.floor(Math.random() * 20); }
      }
    }
    zone.style.transform = "translate(" + (x - MARGE) + "px," + (y - MARGE) + "px)";
    image.style.transform = Math.cos(angle) < 0 ? "scaleX(-1)" : "none";
  }

  zone.addEventListener("click", function (e) {
    e.preventDefault();
    e.stopPropagation();
    decalage++;
    montrer();
  });
  window.addEventListener("scroll", function () { tic = 0; }, true);
  window.setInterval(avancer, 66);
  avancer();
})();
