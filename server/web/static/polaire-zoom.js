// Zoom des polaires (RG-NAV-88) : pincer à deux doigts, molette avec Ctrl ou
// seule, boutons « + » et « − », double toucher ; déplacement de l'image
// agrandie au doigt ou à la souris. Le zoom s'applique au dessin du cadre
// div.polaire et il est gardé quand ce dessin est remplacé (polaire en direct,
// « Rejouer »). Styles posés par script (Content-Security-Policy).
(function () {
  "use strict";
  var MAX = 6;
  document.querySelectorAll("div.polaire").forEach(function (cadre) {
    var z = 1, x = 0, y = 0, points = {}, dernierToucher = 0;

    function appliquer() {
      var svg = cadre.querySelector("svg");
      var l = cadre.clientWidth, h = cadre.clientHeight;
      x = Math.min(0, Math.max(l * (1 - z), x));
      y = Math.min(0, Math.max(h * (1 - z), y));
      if (svg) {
        svg.style.transformOrigin = "0 0";
        // Origine au coin du cadre : un dessin centré garde sa marge.
        var m = Math.max(0, (l - (parseFloat(getComputedStyle(svg).width) || l)) / 2);
        svg.style.transform = z > 1 ? "translate(" + (x + m * (z - 1)) + "px," + y + "px) scale(" + z + ")" : "";
      }
      cadre.style.overflow = "hidden";
      // Image agrandie : le doigt la déplace ; sinon il fait défiler la page.
      cadre.style.touchAction = z > 1 ? "none" : "pan-y";
      moins.disabled = z <= 1;
      plus.disabled = z >= MAX;
    }

    // Zoom [k] autour du point (px, py) du cadre.
    function zoomer(k, px, py) {
      var n = Math.min(MAX, Math.max(1, z * k));
      x = px - (px - x) * n / z;
      y = py - (py - y) * n / z;
      z = n;
      appliquer();
    }

    function centre(k) { zoomer(k, cadre.clientWidth / 2, cadre.clientHeight / 2); }

    function bouton(texte, action) {
      var b = document.createElement("button");
      b.type = "button";
      b.className = "secondaire";
      b.textContent = texte;
      b.addEventListener("click", action);
      barre.appendChild(b);
      return b;
    }

    function ou(e) {
      var r = cadre.getBoundingClientRect();
      return { x: e.clientX - r.left, y: e.clientY - r.top };
    }

    var barre = document.createElement("div");
    barre.className = "zoom-polaire";
    var moins = bouton("−", function () { centre(1 / 1.5); });
    var plus = bouton("+", function () { centre(1.5); });
    moins.setAttribute("aria-label", "Zoom −");
    plus.setAttribute("aria-label", "Zoom +");
    cadre.parentNode.insertBefore(barre, cadre);

    cadre.addEventListener("wheel", function (e) {
      // Sans Ctrl, la molette fait défiler la page tant que l'image est entière.
      if (!e.ctrlKey && z <= 1) { return; }
      e.preventDefault();
      var p = ou(e);
      zoomer(e.deltaY < 0 ? 1.2 : 1 / 1.2, p.x, p.y);
    }, { passive: false });

    cadre.addEventListener("dblclick", function (e) {
      var p = ou(e);
      zoomer(z > 1 ? 1 / z : 2, p.x, p.y);
    });

    cadre.addEventListener("pointerdown", function (e) {
      points[e.pointerId] = ou(e);
      // Double toucher (dblclick n'est pas envoyé partout au doigt).
      if (e.pointerType === "touch" && Object.keys(points).length === 1) {
        if (e.timeStamp - dernierToucher < 300) {
          zoomer(z > 1 ? 1 / z : 2, points[e.pointerId].x, points[e.pointerId].y);
          dernierToucher = 0;
        } else {
          dernierToucher = e.timeStamp;
        }
      }
    });
    cadre.addEventListener("pointermove", function (e) {
      var avant = points[e.pointerId];
      if (!avant) { return; }
      var p = ou(e);
      var autre = Object.keys(points).filter(function (k) { return k !== String(e.pointerId); })[0];
      if (autre !== undefined) {
        var a = points[autre];
        var d0 = Math.hypot(avant.x - a.x, avant.y - a.y), d1 = Math.hypot(p.x - a.x, p.y - a.y);
        if (d0 > 0) { zoomer(d1 / d0, (p.x + a.x) / 2, (p.y + a.y) / 2); }
      } else if (z > 1) {
        x += p.x - avant.x;
        y += p.y - avant.y;
        appliquer();
      }
      points[e.pointerId] = p;
    });
    ["pointerup", "pointercancel", "pointerleave"].forEach(function (n) {
      cadre.addEventListener(n, function (e) { delete points[e.pointerId]; });
    });

    new MutationObserver(appliquer).observe(cadre, { childList: true });
    appliquer();
  });
}());
