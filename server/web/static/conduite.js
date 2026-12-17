// Conduite d'une navigation depuis l'Application web (RG-WEB-05 à RG-WEB-07,
// D-163) : avant l'envoi d'un formulaire « avec-position » (démarrage,
// « Envoyer position », note, fin, SOS), demande la position à la
// géolocalisation du navigateur Internet et joint le décalage horaire ;
// refusée ou indisponible, la page dit la cause réelle et le formulaire
// part sans position, sauf « Envoyer position » et le début, qui proposent
// de choisir la position sur une carte (RG-WEB-05, D-212, D-217). Sur la page
// d'une navigation en cours, envoie les positions automatiques à la
// fréquence de la navigation tant que la page reste ouverte, et ouvre la
// fenêtre de confirmation de « Terminer la navigation ».
(function () {
  "use strict";
  var geo = navigator.geolocation;

  function champ(form, nom) {
    return form.querySelector('input[name="' + nom + '"]');
  }

  function decalage() {
    return String(-new Date().getTimezoneOffset());
  }

  function heure() {
    var d = new Date();
    return ("0" + d.getHours()).slice(-2) + ":" + ("0" + d.getMinutes()).slice(-2);
  }

  // Langue de la page (<html lang>, D-231) : textes en français ou en
  // anglais.
  var anglais = document.documentElement.lang === "en";
  function tr(fr, en) { return anglais ? en : fr; }

  // Causes de l'absence de position (RG-WEB-05), mêmes textes que
  // messageCause de web_conduite.go (et leur traduction, langue_textes.go).
  var causes = anglais ? {
    refusee: "Location denied for this site: allow it in your web browser's site settings.",
    systeme: "Position not found: the location of your phone or computer is probably turned off; turn it on in its settings.",
    delai: "Timed out: your position was not found in time.",
    http: "Page opened over insecure http: the web browser does not give the position. Open the address over https.",
    absente: "Your web browser does not give a position."
  } : {
    refusee: "Localisation refusée pour ce site : autorisez-la dans les réglages du site de votre navigateur Internet.",
    systeme: "Position introuvable : la localisation de votre téléphone ou de votre ordinateur est sans doute coupée ; activez-la dans ses réglages.",
    delai: "Délai dépassé : votre position n'a pas été trouvée à temps.",
    http: "Page ouverte en http non sécurisé : le navigateur Internet ne donne pas la position. Ouvrez l'adresse en https.",
    absente: "Votre navigateur Internet ne donne pas de position."
  };

  // localiser : fini(position) ou fini(null, cause), cause parmi celles
  // de « causes ».
  function localiser(fini) {
    if (window.isSecureContext === false) {
      fini(null, "http");
      return;
    }
    if (!geo) {
      fini(null, "absente");
      return;
    }
    geo.getCurrentPosition(function (p) { fini(p); }, function (e) {
      var c = e && e.code;
      fini(null, c === 1 ? "refusee" : c === 3 ? "delai" : "systeme");
    }, { enableHighAccuracy: true, timeout: 15000, maximumAge: 60000 });
  }

  // Carte où choisir une position (RG-WEB-05, D-212) : fond OpenStreetMap
  // et balisage OpenSeaMap (RG-NAV-29) en dalles de 256 pixels ; glisser
  // la déplace, « + » et « − » changent le zoom, toucher la carte pose la
  // marque et remplit la latitude et la longitude.
  var T = 256;
  function enPixels(la, lo, z) {
    var n = T * Math.pow(2, z);
    var s = Math.sin(Math.max(-85, Math.min(85, la)) * Math.PI / 180);
    return [(lo + 180) / 360 * n, (0.5 - Math.log((1 + s) / (1 - s)) / (4 * Math.PI)) * n];
  }
  function enDegres(x, y, z) {
    var n = T * Math.pow(2, z);
    var m = Math.PI - 2 * Math.PI * y / n;
    var lo = x / n * 360 - 180;
    lo = ((lo + 180) % 360 + 360) % 360 - 180;
    return [180 / Math.PI * Math.atan(0.5 * (Math.exp(m) - Math.exp(-m))), lo];
  }

  function preparerCarte(bloc) {
    if (!bloc || bloc.getAttribute("data-prete") === "oui") {
      return;
    }
    bloc.setAttribute("data-prete", "oui");
    var vue = bloc.querySelector(".choix-carte-vue");
    var boutons = bloc.querySelector(".choix-carte-zoom");
    var cLat = bloc.querySelector('[data-champ="latitude"]');
    var cLon = bloc.querySelector('[data-champ="longitude"]');
    vue.hidden = false;
    boutons.hidden = false;
    var z = parseInt(bloc.getAttribute("data-zoom"), 10) || 5;
    var centre = enPixels(parseFloat(bloc.getAttribute("data-latitude")) || 46.5, parseFloat(bloc.getAttribute("data-longitude")) || -2.5, z);
    var marque = null;
    var couche = document.createElement("div");
    couche.className = "couche";
    vue.appendChild(couche);

    function dessiner() {
      var l = vue.clientWidth, h = vue.clientHeight, n = Math.pow(2, z);
      var x0 = centre[0] - l / 2, y0 = centre[1] - h / 2;
      couche.style.transform = "";
      while (couche.firstChild) { couche.removeChild(couche.firstChild); }
      for (var ty = Math.floor(y0 / T); ty * T < y0 + h; ty++) {
        if (ty < 0 || ty >= n) { continue; }
        for (var tx = Math.floor(x0 / T); tx * T < x0 + l; tx++) {
          var chemin = "/" + z + "/" + (((tx % n) + n) % n) + "/" + ty + ".png";
          ["https://tile.openstreetmap.org", "https://tiles.openseamap.org/seamark"].forEach(function (base) {
            var img = document.createElement("img");
            img.src = base + chemin;
            img.alt = "";
            img.draggable = false;
            img.style.left = (tx * T - x0) + "px";
            img.style.top = (ty * T - y0) + "px";
            couche.appendChild(img);
          });
        }
      }
      if (marque) {
        var p = enPixels(marque[0], marque[1], z);
        var m = document.createElement("span");
        m.className = "marque";
        m.style.left = (p[0] - x0) + "px";
        m.style.top = (p[1] - y0) + "px";
        couche.appendChild(m);
      }
    }

    function poser(ll, recentrer) {
      marque = ll;
      cLat.value = ll[0].toFixed(5);
      cLon.value = ll[1].toFixed(5);
      if (recentrer) { centre = enPixels(ll[0], ll[1], z); }
      dessiner();
      // Point posé, annoncé à static/destination.js (D-331).
      var ev;
      try { ev = new CustomEvent("nl-point", { detail: { latitude: ll[0], longitude: ll[1] } }); } catch (e) { ev = null; }
      if (ev) { bloc.dispatchEvent(ev); }
    }

    var depart = null;
    var bouge = false;
    vue.addEventListener("pointerdown", function (ev) {
      depart = [ev.clientX, ev.clientY];
      bouge = false;
      if (vue.setPointerCapture) { vue.setPointerCapture(ev.pointerId); }
    });
    vue.addEventListener("pointermove", function (ev) {
      if (!depart) { return; }
      var dx = ev.clientX - depart[0], dy = ev.clientY - depart[1];
      if (Math.abs(dx) + Math.abs(dy) > 6) { bouge = true; }
      if (bouge) { couche.style.transform = "translate(" + dx + "px," + dy + "px)"; }
    });
    vue.addEventListener("pointerup", function (ev) {
      if (!depart) { return; }
      var dx = ev.clientX - depart[0], dy = ev.clientY - depart[1];
      depart = null;
      if (bouge) {
        centre = [centre[0] - dx, centre[1] - dy];
        dessiner();
        return;
      }
      var r = vue.getBoundingClientRect();
      poser(enDegres(centre[0] - vue.clientWidth / 2 + ev.clientX - r.left, centre[1] - vue.clientHeight / 2 + ev.clientY - r.top, z), false);
    });
    vue.addEventListener("pointercancel", function () { depart = null; dessiner(); });
    Array.prototype.forEach.call(boutons.querySelectorAll("button[data-zoom]"), function (b) {
      b.addEventListener("click", function () {
        var nz = Math.max(2, Math.min(18, z + parseInt(b.getAttribute("data-zoom"), 10)));
        var f = Math.pow(2, nz - z);
        centre = [centre[0] * f, centre[1] * f];
        z = nz;
        dessiner();
      });
    });
    function saisie() {
      var la = parseFloat(cLat.value), lo = parseFloat(cLon.value);
      if (la >= -90 && la <= 90 && lo >= -180 && lo <= 180) { poser([la, lo], true); }
    }
    cLat.addEventListener("change", saisie);
    cLon.addEventListener("change", saisie);
    window.addEventListener("resize", dessiner);
    // Position déjà choisie (démarrage refusé par le serveur) : marque posée.
    if (cLat.value !== "" && cLon.value !== "") { saisie(); } else { dessiner(); }
  }

  // Carte de « Destination sur la carte » (static/destination.js, D-331).
  window.nlPreparerCarte = preparerCarte;

  // ouvrirChoix : montre le choix de position avec la cause.
  function ouvrirChoix(zone, erreur) {
    if (!zone) { return; }
    var c = zone.querySelector("[data-cause]");
    if (c) {
      c.textContent = (causes[erreur] || causes.absente) + tr(" Vous pouvez choisir la position sur la carte.", " You can choose the position on the map.");
      c.hidden = false;
    }
    zone.hidden = false;
    // Le choix de la position propose déjà de démarrer : pas de second bouton.
    var envoi = zone.id === "choix-debut" && zone.closest("form").querySelector("[data-bouton-debut]");
    if (envoi) { envoi.hidden = true; }
    if (zone.tagName === "DETAILS") { zone.open = true; }
    preparerCarte(zone.querySelector(".choix-carte"));
    zone.scrollIntoView({ block: "start", behavior: "smooth" });
  }

  Array.prototype.forEach.call(document.querySelectorAll("details.choix-position"), function (z) {
    z.addEventListener("toggle", function () {
      if (z.open) { preparerCarte(z.querySelector(".choix-carte")); }
    });
  });
  Array.prototype.forEach.call(document.querySelectorAll("form:not(.avec-position) .choix-carte"), function (b) {
    if (!b.closest("details")) { preparerCarte(b); }
  });
  Array.prototype.forEach.call(document.querySelectorAll('input[name="decalage"]'), function (d) {
    d.value = decalage();
  });

  function remplir(valeurs, p) {
    valeurs.decalage = decalage();
    if (p) {
      valeurs.latitude = String(p.coords.latitude);
      valeurs.longitude = String(p.coords.longitude);
      valeurs.precision = p.coords.accuracy ? String(Math.round(p.coords.accuracy)) : "";
      // Vitesse et route sur le fond, quand l'appareil les donne (RG-NAV-51).
      var vit = p.coords.speed, cap = p.coords.heading;
      if (typeof vit === "number" && isFinite(vit) && vit >= 0 && typeof cap === "number" && isFinite(cap) && cap >= 0 && cap < 360) {
        valeurs.vitesseNoeuds = (vit * 3600 / 1852).toFixed(2);
        valeurs.routeDegres = String(Math.round(cap) % 360);
      }
    }
    return valeurs;
  }

  var formulaires = document.querySelectorAll("form.avec-position");
  Array.prototype.forEach.call(formulaires, function (form) {
    var d = champ(form, "decalage");
    if (d) { d.value = decalage(); }
    form.addEventListener("submit", function (ev) {
      // « Ajouter l'ami » (formaction) : envoi sans position (D-258).
      if (form.getAttribute("data-pret") === "oui" || (ev.submitter && ev.submitter.hasAttribute("formaction"))) {
        return;
      }
      ev.preventDefault();
      var etat = form.querySelector("[data-etat-position]");
      if (etat) { etat.textContent = tr("Recherche de votre position…", "Finding your position…"); }
      Array.prototype.forEach.call(form.querySelectorAll("button[type=submit]"), function (b) { b.disabled = true; });
      localiser(function (p, erreur) {
        var v = remplir({}, p);
        Object.keys(v).forEach(function (nom) {
          var c = champ(form, nom);
          if (c) { c.value = v[nom]; }
        });
        var cause = champ(form, "cause");
        if (cause) { cause.value = erreur || ""; }
        var choix = form.getAttribute("data-choix");
        if (erreur && (choix === "position" || choix === "debut")) {
          // RG-WEB-05 : rien ne part ; choix de la position sur la carte.
          if (etat) { etat.textContent = causes[erreur]; }
          Array.prototype.forEach.call(form.querySelectorAll("button[type=submit]"), function (b) { b.disabled = false; });
          ouvrirChoix(document.getElementById(choix === "debut" ? "choix-debut" : "choix-position"), erreur);
          return;
        }
        if (etat && erreur) {
          etat.textContent = causes[erreur] + tr(" Envoi sans position.", " Sending without a position.");
        }
        form.setAttribute("data-pret", "oui");
        form.submit();
      });
    });
  });

  // Début de navigation : avec la position choisie sur la carte, ou sans
  // position (RG-WEB-05, D-217).
  var debut = document.getElementById("choix-debut");
  if (debut) {
    var formDebut = debut.closest("form");
    var partir = function () {
      formDebut.setAttribute("data-pret", "oui");
      formDebut.submit();
    };
    debut.querySelector("[data-avec-carte]").addEventListener("click", function () {
      var la = debut.querySelector('[data-champ="latitude"]').value, lo = debut.querySelector('[data-champ="longitude"]').value;
      var c = debut.querySelector("[data-cause]");
      if (la === "" || lo === "") {
        c.hidden = false;
        c.textContent = tr("Touchez la carte ou indiquez la latitude et la longitude de votre position.",
          "Touch the map or enter the latitude and longitude of your position.");
        return;
      }
      champ(formDebut, "latitude").value = la;
      champ(formDebut, "longitude").value = lo;
      champ(formDebut, "precision").value = "";
      champ(formDebut, "choisie").value = "carte";
      partir();
    });
    debut.querySelector("[data-sans-position]").addEventListener("click", partir);
    // Démarrage refusé par le serveur : le choix reste ouvert avec la
    // position choisie, et la page montre le refus près des boutons.
    if (!debut.hidden) { preparerCarte(debut.querySelector(".choix-carte")); }
  }
  var refus = document.getElementById("refus-demarrage");
  if (refus) { refus.scrollIntoView({ block: "center" }); }

  // « Terminer la navigation » (RG-NAV-13, D-178) : fenêtre de confirmation
  // après le clic ; sans fenêtre possible, le formulaire part et le serveur
  // pose la même question sur une page.
  var terminer = document.getElementById("terminer");
  var fenetre = document.getElementById("confirmer-fin");
  if (terminer && fenetre && typeof fenetre.showModal === "function") {
    terminer.addEventListener("submit", function (ev) {
      ev.preventDefault();
      fenetre.showModal();
    });
    Array.prototype.forEach.call(fenetre.querySelectorAll("[data-fermer]"), function (a) {
      a.addEventListener("click", function (ev) {
        ev.preventDefault();
        fenetre.close();
      });
    });
  }

  // Chronomètre « Depuis le début », « Dernier envoi » et « prochain prévu »
  // (RG-NAV-10, D-229), comme l'écran de l'application mobile.
  var chrono = document.getElementById("chrono");
  var infos = document.getElementById("infos-nav");
  function deuxChiffres(n) { return ("0" + n).slice(-2); }
  function hhmm(ms) {
    var d = new Date(ms);
    return deuxChiffres(d.getHours()) + ":" + deuxChiffres(d.getMinutes());
  }
  function majInfos() {
    var debutS = chrono ? parseInt(chrono.getAttribute("data-debut"), 10) : 0;
    if (debutS > 0) {
      var s = Math.max(0, Math.floor(Date.now() / 1000) - debutS);
      document.getElementById("chrono-valeur").textContent =
        deuxChiffres(Math.floor(s / 3600)) + ":" + deuxChiffres(Math.floor(s / 60) % 60) + ":" + deuxChiffres(s % 60);
    }
    if (infos) {
      var dernier = parseInt(infos.getAttribute("data-dernier"), 10);
      var f = parseInt(infos.getAttribute("data-frequence"), 10);
      if (dernier > 0) {
        infos.querySelector("[data-dernier-heure]").textContent = hhmm(dernier * 1000);
        if (f > 0) {
          var prochain = dernier * 1000 + f * 1000; // secondes (RG-NAV-05, D-372)
          infos.querySelector("[data-prochain-heure]").textContent = hhmm(prochain);
          infos.querySelector("[data-prochain]").hidden = false;
        }
      }
    }
  }
  if (chrono) {
    majInfos();
    window.setInterval(majInfos, 1000);
  }

  // « Note », « Photo » et « Vocal » : trois boutons compacts ; « Note » ouvre
  // la saisie, « Photo » et « Vocal » choisissent le fichier et l'envoient.
  var rangeeSaisie = document.getElementById("note-photo-vocal");
  var formSaisie = document.getElementById("conduite");
  if (rangeeSaisie && formSaisie) {
    var fichier = document.getElementById("conduite-fichier");
    var texteSaisie = document.getElementById("conduite-texte");
    Array.prototype.forEach.call(rangeeSaisie.querySelectorAll("button[data-saisie]"), function (b) { b.hidden = false; });
    formSaisie.classList.add("replie");
    var accepte = fichier.getAttribute("accept");
    var etiquetteFichier = formSaisie.querySelector('label[for="conduite-fichier"]');
    var panneau = document.getElementById("media-saisie");
    var video = document.getElementById("media-video");
    var etat = document.getElementById("media-etat");
    var action = document.getElementById("media-action");
    var annuler = document.getElementById("media-annuler");
    var flux = null, enregistreur = null, minuteur = null, auDeclic = null;

    // « Note » : texte seul, aucun fichier à choisir.
    function modeNote(oui) {
      if (etiquetteFichier) { etiquetteFichier.hidden = oui; }
      fichier.hidden = oui;
      if (oui) { fichier.value = ""; }
    }
    function fermer() {
      if (minuteur) { window.clearInterval(minuteur); minuteur = null; }
      if (enregistreur && enregistreur.state !== "inactive") { enregistreur.onstop = null; try { enregistreur.stop(); } catch (e) {} }
      enregistreur = null;
      if (flux) { flux.getTracks().forEach(function (t) { t.stop(); }); flux = null; }
      video.srcObject = null;
      panneau.hidden = true;
      auDeclic = null;
    }
    function envoyer(f) {
      var dt = new DataTransfer();
      dt.items.add(f);
      fichier.files = dt.files;
      fermer();
      if (formSaisie.requestSubmit) { formSaisie.requestSubmit(); } else { formSaisie.dispatchEvent(new Event("submit", { cancelable: true })); }
    }
    function ouvrir(libelle) {
      panneau.hidden = false;
      etat.textContent = "";
      action.textContent = libelle;
      action.disabled = false;
    }
    function selecteurSecours(genre) {
      fichier.setAttribute("accept", genre === "photo" ? "image/jpeg" : "audio/mp4,audio/x-m4a,.m4a");
      if (genre === "photo") { fichier.setAttribute("capture", "environment"); } else { fichier.setAttribute("capture", ""); }
      fichier.click();
    }

    function photo() {
      if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) { selecteurSecours("photo"); return; }
      navigator.mediaDevices.getUserMedia({ video: { facingMode: "environment" }, audio: false }).then(function (f) {
        flux = f;
        video.hidden = false;
        video.srcObject = f;
        ouvrir(panneau.getAttribute("data-photo"));
        auDeclic = function () {
          var l = video.videoWidth, h = video.videoHeight;
          if (!l || !h) { return; }
          var e = Math.min(1, 1600 / Math.max(l, h));
          var c = document.createElement("canvas");
          c.width = Math.round(l * e);
          c.height = Math.round(h * e);
          c.getContext("2d").drawImage(video, 0, 0, c.width, c.height);
          c.toBlob(function (b) {
            if (b) { envoyer(new File([b], "photo.jpg", { type: "image/jpeg" })); }
          }, "image/jpeg", 0.85);
        };
      }).catch(function () {
        if (/Android|iPhone|iPad/.test(navigator.userAgent)) { selecteurSecours("photo"); return; }
        ouvrir(panneau.getAttribute("data-photo"));
        action.disabled = true;
        etat.textContent = panneau.getAttribute("data-erreur-camera");
      });
    }

    function vocal() {
      var types = ["audio/mp4;codecs=mp4a.40.2", "audio/mp4"];
      var type = "";
      if (window.MediaRecorder && MediaRecorder.isTypeSupported) {
        for (var i = 0; i < types.length; i++) { if (MediaRecorder.isTypeSupported(types[i])) { type = types[i]; break; } }
      }
      if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia || !type) {
        video.hidden = true;
        ouvrir(panneau.getAttribute("data-enregistrer"));
        action.disabled = true;
        etat.textContent = panneau.getAttribute("data-erreur-format");
        return;
      }
      navigator.mediaDevices.getUserMedia({ audio: true }).then(function (f) {
        flux = f;
        video.hidden = true;
        ouvrir(panneau.getAttribute("data-enregistrer"));
        auDeclic = function () {
          if (enregistreur) { enregistreur.stop(); return; }
          var morceaux = [];
          enregistreur = new MediaRecorder(f, { mimeType: type });
          enregistreur.ondataavailable = function (e) { if (e.data && e.data.size > 0) { morceaux.push(e.data); } };
          enregistreur.onstop = function () {
            envoyer(new File([new Blob(morceaux, { type: "audio/mp4" })], "vocal.m4a", { type: "audio/mp4" }));
          };
          enregistreur.start();
          action.textContent = panneau.getAttribute("data-arreter");
          var debut = Date.now();
          function maj() {
            var s = Math.floor((Date.now() - debut) / 1000);
            etat.textContent = panneau.getAttribute("data-enregistrement") + " : " + s + " s";
            if (s >= 60 && enregistreur) { enregistreur.stop(); }
          }
          maj();
          minuteur = window.setInterval(maj, 500);
        };
      }).catch(function () {
        ouvrir(panneau.getAttribute("data-enregistrer"));
        action.disabled = true;
        etat.textContent = panneau.getAttribute("data-erreur-micro");
      });
    }

    if (panneau) {
      action.addEventListener("click", function () { if (auDeclic) { auDeclic(); } });
      annuler.addEventListener("click", fermer);
    }
    Array.prototype.forEach.call(rangeeSaisie.querySelectorAll("button[data-saisie]"), function (b) {
      b.addEventListener("click", function () {
        var genre = b.getAttribute("data-saisie");
        if (panneau) { fermer(); }
        fichier.setAttribute("accept", accepte);
        fichier.removeAttribute("capture");
        if (genre === "note") {
          modeNote(true);
          formSaisie.classList.remove("replie");
          texteSaisie.focus();
          return;
        }
        modeNote(false);
        if (!panneau) { selecteurSecours(genre); return; }
        formSaisie.classList.add("replie");
        if (genre === "photo") { photo(); } else { vocal(); }
      });
    });
    fichier.addEventListener("change", function () {
      if (fichier.files && fichier.files.length > 0) {
        if (formSaisie.requestSubmit) { formSaisie.requestSubmit(); } else { formSaisie.dispatchEvent(new Event("submit", { cancelable: true })); }
      }
    });
  }

  // Textes modèles (RG-SOS-02, RG-JRN-11, D-211) : curseur à la fin ; le
  // choix du bateau (SOS) ou d'« Incident - avarie » (note) pose le modèle
  // tant que le texte est vide ou encore un modèle.
  Array.prototype.forEach.call(document.querySelectorAll("textarea[data-modele]"), function (t) {
    var modele = t.getAttribute("data-modele");
    var choix = document.querySelector('select[data-modele-pour="' + t.id + '"]');
    var poses = [t.value];
    function fin() {
      window.setTimeout(function () { t.selectionStart = t.selectionEnd = t.value.length; }, 0);
    }
    t.addEventListener("focus", function () {
      if (poses.indexOf(t.value) >= 0) { fin(); }
    });
    if (choix) {
      choix.addEventListener("change", function () {
        if (t.value !== "" && poses.indexOf(t.value) < 0) { return; }
        var o = choix.options[choix.selectedIndex];
        var nom = o && o.getAttribute("data-nom");
        t.value = nom ? modele.replace("{bateau}", nom) : "";
        poses.push(t.value);
        if (nom) { t.focus(); fin(); }
      });
    }
  });

  // Écran « Vitesse & cap » (RG-NAV-44, D-334) : vitesse et route
  // au fond en degrés lues sur la géolocalisation du navigateur Internet,
  // sans rien envoyer ; même filtre que l'application mobile
  // (FiltreVitesseRoute, app/lib/reel/filtre_vitesse.dart, D-320), sans le
  // tri sur la précision de la vitesse, que le navigateur Internet ne donne
  // pas. Écran gardé allumé tant qu'il est ouvert, si le navigateur Internet
  // le permet (Screen Wake Lock).
  var ouvrirVitesse = document.getElementById("ouvrir-vitesse-cap");
  var ecranVitesse = document.getElementById("vitesse-cap");
  if (ouvrirVitesse && ecranVitesse) {
    (function () {
      var NOEUD = 1852 / 3600; // m/s
      var TAU = 3, PRECISION_MAX = 20, ACCELERATION_MAX = 2, REJETS_MAX = 3;
      var SECOURS_MS = 10000, PEREMPTION_MS = 15000, SEUIL_AFFICHAGE = 0.5, SEUIL_MASQUAGE = 0.3;
      var valeurVitesse = document.getElementById("vitesse-valeur");
      var valeurRoute = document.getElementById("route-valeur");
      var etat = document.getElementById("vitesse-etat");
      var graphe = document.getElementById("graphe-vitesse");
      var boussole = document.getElementById("boussole");
      var moities = ecranVitesse.querySelector(".moities");
      var legendeVitesseGps = document.getElementById("vitesse-gps"), legendeVitesse = document.getElementById("vitesse-lisse");
      var legendeRouteGps = document.getElementById("route-gps"), legendeRoute = document.getElementById("route-lisse");
      var dernierPoint = 0, HISTORIQUE_MAX_MS = 2 * 3600 * 1000;
      var retour = document.getElementById("vitesse-retour");
      // Unité choisie sur cet écran, gardée par le navigateur Internet
      // (RG-NAV-47, D-368) ; nœuds par défaut.
      var choixUnite = document.getElementById("vitesse-unite");
      var UNITES = { "kn": 1, "km/h": 1.852, "m/s": NOEUD, "mph": 1852 / 1609.344 };
      var CLE_UNITE = "nautilink.uniteVitesse";
      try {
        var gardee = window.localStorage.getItem(CLE_UNITE);
        if (gardee && Object.prototype.hasOwnProperty.call(UNITES, gardee)) { choixUnite.value = gardee; }
      } catch (e) { /* stockage refusé : nœuds */ }
      var suivi = null, horloge = null, verrou = null, avant = null, f = null;

      function degres(rad) { return (rad * 180 / Math.PI + 360) % 360; }

      // Vitesse (m/s) et route (degrés) entre deux positions séparées d'au
      // moins 10 s, quand le navigateur Internet ne donne pas la vitesse.
      function secours(m) {
        var r = f.reference;
        if (!r) { f.reference = m; return null; }
        var duree = m.heure - r.heure;
        if (duree < SECOURS_MS) { return null; }
        f.reference = m;
        var p1 = r.la * Math.PI / 180, p2 = m.la * Math.PI / 180;
        var dp = p2 - p1, dl = (m.lo - r.lo) * Math.PI / 180;
        var h = Math.sin(dp / 2) * Math.sin(dp / 2) + Math.cos(p1) * Math.cos(p2) * Math.sin(dl / 2) * Math.sin(dl / 2);
        var distance = 2 * 6371000 * Math.asin(Math.min(1, Math.sqrt(h)));
        var cap = Math.atan2(Math.sin(dl) * Math.cos(p2), Math.cos(p1) * Math.sin(p2) - Math.sin(p1) * Math.cos(p2) * Math.cos(dl));
        return [distance / (duree / 1000), degres(cap)];
      }

      function ajouter(p) {
        var c = p.coords;
        var m = { heure: p.timestamp, la: c.latitude, lo: c.longitude };
        var avantH = f.heure;
        if (avantH !== null && m.heure <= avantH) { return; }
        if (c.accuracy > PRECISION_MAX) { return; }
        var v, cap = null;
        if (typeof c.speed === "number" && c.speed >= 0) {
          v = c.speed;
          if (typeof c.heading === "number" && c.heading >= 0) { cap = c.heading; }
          f.reference = null;
        } else {
          var s = secours(m);
          if (!s) { return; }
          v = s[0];
          cap = s[1];
        }
        var dt = avantH === null ? 0 : (m.heure - avantH) / 1000;
        if (f.brute !== null && dt > 0 && Math.abs(v - f.brute) / dt > ACCELERATION_MAX && f.rejets < REJETS_MAX) {
          f.rejets++;
          return;
        }
        f.rejets = 0;
        f.gps = { v: v, cap: cap, heure: Date.now() };
        var rad = cap !== null ? cap * Math.PI / 180
          : (f.nord !== null && (f.nord !== 0 || f.est !== 0)) ? Math.atan2(f.est, f.nord) : 0;
        var vn = v * Math.cos(rad), ve = v * Math.sin(rad);
        if (f.nord === null) {
          f.nord = vn;
          f.est = ve;
        } else {
          var a = 1 - Math.exp(-dt / TAU);
          f.nord += a * (vn - f.nord);
          f.est += a * (ve - f.est);
        }
        f.heure = m.heure;
        f.brute = v;
        var noeuds = Math.sqrt(f.nord * f.nord + f.est * f.est) / NOEUD;
        if (noeuds >= SEUIL_AFFICHAGE) { f.route = true; } else if (noeuds < SEUIL_MASQUAGE) { f.route = false; }
      }

      // Angle du vent réel par rapport à la route (RG-NAV-44, D-394) : vent
      // reçu du serveur (relu avec la page), route filtrée ; positif :
      // tribord. Sans vent, zone cachée ; sans route, « — ».
      var zoneVent = document.getElementById("vitesse-vent");
      function afficherVent(route) {
        var v = document.querySelector("#vent-donnees [data-direction]");
        if (!zoneVent) { return; }
        if (!v) { zoneVent.hidden = true; return; }
        zoneVent.hidden = false;
        var angle = null;
        if (route !== null) {
          angle = (Number(v.getAttribute("data-direction")) - route) % 360;
          if (angle < 0) { angle += 360; }
          if (angle > 180) { angle -= 360; }
          angle = Math.round(angle);
        }
        var texte = "—";
        if (angle !== null) {
          texte = Math.abs(angle) + "°" + (angle === 0 || Math.abs(angle) === 180 ? ""
            : " " + zoneVent.getAttribute(angle > 0 ? "data-tribord" : "data-babord"));
        }
        document.getElementById("vent-angle").textContent = texte;
        document.getElementById("vent-detail").textContent = v.getAttribute("data-detail");
        var fleche = document.getElementById("vent-fleche");
        fleche.setAttribute("transform", "rotate(" + (angle === null ? 0 : angle) + ")");
        fleche.style.visibility = angle === null ? "hidden" : "visible";
      }

      // « — » tant qu'aucune mesure n'est retenue ou si la dernière a plus
      // de 15 s ; route masquée sous 0,3 nœud.
      function afficher() {
        if (f.heure === null || Date.now() - f.heure > PEREMPTION_MS) {
          valeurVitesse.textContent = "—";
          valeurRoute.textContent = "—";
          afficherVent(null);
          dessiner(null, null);
          return;
        }
        var v = (Math.sqrt(f.nord * f.nord + f.est * f.est) / NOEUD * UNITES[choixUnite.value]).toFixed(1);
        valeurVitesse.textContent = anglais ? v : v.replace(".", ",");
        valeurRoute.textContent = f.route
          ? ("00" + Math.round(degres(Math.atan2(f.est, f.nord))) % 360).slice(-3) : "—";
        var routeFiltree = f.route ? degres(Math.atan2(f.est, f.nord)) : null;
        afficherVent(routeFiltree);
        dessiner(noeuds, routeFiltree);
      }

      // Graphe de la vitesse, boussole et légendes, comme l'application
      // mobile : « GPS » est la dernière mesure brute (15 s au plus).
      function dessiner(noeuds, routeFiltree) {
        var nuit = document.documentElement.classList.contains("nuit");
        var maintenant = Date.now(), k = UNITES[choixUnite.value];
        var gps = f.gps && maintenant - f.gps.heure <= PEREMPTION_MS ? f.gps : null;
        var gpsNoeuds = gps ? gps.v / NOEUD : null;
        var routeGps = gps && gps.cap !== null ? Math.round(gps.cap) % 360 : null;
        function nombre(n) { var t = n.toFixed(1); return anglais ? t : t.replace(".", ","); }
        function trois(r) { return ("00" + r).slice(-3); }
        legendeVitesseGps.textContent = "GPS " + (gpsNoeuds === null ? "—" : nombre(gpsNoeuds * k));
        legendeVitesse.textContent = legendeVitesse.getAttribute("data-titre") + " " + (noeuds === null ? "—" : nombre(noeuds * k));
        legendeRouteGps.textContent = "GPS " + (routeGps === null ? "—" : trois(routeGps));
        legendeRoute.textContent = legendeRoute.getAttribute("data-titre") + " " + (routeFiltree === null ? "—" : trois(Math.round(routeFiltree) % 360));
        if (noeuds !== null && maintenant - dernierPoint >= 1000) {
          dernierPoint = maintenant;
          f.hist.push([maintenant, noeuds]);
          while (f.hist.length && maintenant - f.hist[0][0] > HISTORIQUE_MAX_MS) { f.hist.shift(); }
        }
        if (window.NLVitesse) {
          var barres = [];
          if (noeuds !== null) { barres.push({ v: noeuds * k, gps: false }); }
          if (gpsNoeuds !== null) { barres.push({ v: gpsNoeuds * k, gps: true }); }
          window.NLVitesse.graphe(graphe, {
            historique: f.hist.map(function (q) { return [q[0], q[1] * k]; }),
            debut: Math.max(f.ouverture, maintenant - HISTORIQUE_MAX_MS), fin: maintenant,
            barres: barres, nuit: nuit, unite: choixUnite.value
          });
          var v = document.querySelector("#vent-donnees [data-direction]");
          window.NLVitesse.boussole(boussole, {
            route: routeFiltree, nuit: nuit,
            vent: v ? Number(v.getAttribute("data-direction")) : null
          });
        }
      }

      function garderAllume() {
        if (ecranVitesse.hidden || verrou || !navigator.wakeLock) { return; }
        navigator.wakeLock.request("screen").then(function (v) {
          verrou = v;
          v.addEventListener("release", function () { if (verrou === v) { verrou = null; } });
          if (ecranVitesse.hidden) { lacher(); }
        }).catch(function () {});
      }
      function lacher() {
        if (verrou) { var v = verrou; verrou = null; v.release().catch(function () {}); }
      }
      // Le verrou tombe quand la page est cachée : repris à son retour.
      document.addEventListener("visibilitychange", function () {
        if (document.visibilityState === "visible") { garderAllume(); }
      });

      function ouvrir() {
        f = { nord: null, est: null, heure: null, brute: null, rejets: 0, route: false, reference: null, gps: null, hist: [], ouverture: Date.now() };
        moities.className = "moities";
        avant = document.activeElement;
        ecranVitesse.hidden = false;
        document.documentElement.style.overflow = "hidden";
        etat.textContent = "";
        afficher();
        if (window.isSecureContext === false) {
          etat.textContent = causes.http;
        } else if (!geo) {
          etat.textContent = causes.absente;
        } else {
          suivi = geo.watchPosition(function (p) {
            // Position écartée car trop imprécise (PRECISION_MAX) : le dire,
            // sinon l'écran reste sur « — » sans explication.
            var precision = p.coords && p.coords.accuracy;
            etat.textContent = precision > PRECISION_MAX
              ? tr("Position trop imprécise (± " + Math.round(precision) + " m, " + PRECISION_MAX + " m au plus) : vitesse et route indisponibles.",
                "Position too inaccurate (± " + Math.round(precision) + " m, " + PRECISION_MAX + " m at most): speed and course unavailable.")
              : "";
            ajouter(p);
            afficher();
          }, function (e) {
            var c = e && e.code;
            etat.textContent = causes[c === 1 ? "refusee" : c === 3 ? "delai" : "systeme"];
          }, { enableHighAccuracy: true, maximumAge: 0 });
        }
        horloge = window.setInterval(afficher, 1000);
        garderAllume();
        retour.focus();
      }

      function fermer() {
        if (suivi !== null) { geo.clearWatch(suivi); suivi = null; }
        window.clearInterval(horloge);
        lacher();
        ecranVitesse.hidden = true;
        document.documentElement.style.overflow = "";
        if (avant && avant.focus) { avant.focus(); }
      }

      choixUnite.addEventListener("change", function () {
        try { window.localStorage.setItem(CLE_UNITE, choixUnite.value); } catch (e) { /* choix de cette page seulement */ }
        if (f) { afficher(); }
      });
      retour.addEventListener("click", fermer);
      // Toucher une moitié l'affiche en pleine page, de nouveau pour
      // revenir aux deux (D-368) ; le choix de l'unité ne compte pas.
      [["moitie-vitesse", "pleine-vitesse"], ["moitie-route", "pleine-route"]].forEach(function (m) {
        var el = document.getElementById(m[0]);
        function basculer() {
          var ouverte = moities.classList.contains(m[1]);
          moities.className = ouverte ? "moities" : "moities " + m[1];
          if (f) { afficher(); }
        }
        el.addEventListener("click", function (ev) { if (!ev.target.closest("select")) { basculer(); } });
        el.addEventListener("keydown", function (ev) {
          if ((ev.key === "Enter" || ev.key === " ") && ev.target === el) { ev.preventDefault(); basculer(); }
        });
      });
      window.addEventListener("resize", function () { if (f && !ecranVitesse.hidden) { afficher(); } });
      ecranVitesse.addEventListener("keydown", function (ev) {
        if (ev.key === "Escape") { fermer(); }
      });
      ouvrirVitesse.addEventListener("click", ouvrir);
      ouvrirVitesse.hidden = false;
    }());
  }

  var auto = document.getElementById("positions-auto");
  var secondes = auto ? parseInt(auto.getAttribute("data-frequence"), 10) : 0;
  if (!auto || !window.fetch || !window.URLSearchParams || !(secondes > 0)) {
    return;
  }
  var texte = auto.textContent;
  var minuterie;

  function annoncer(s) {
    auto.textContent = texte ? texte + " " + s : s;
  }

  function envoyer() {
    localiser(function (p, erreur) {
      if (!p) {
        annoncer(causes[erreur] + (erreur === "refusee" || erreur === "http"
          ? tr(" Aucune position automatique n'est envoyée.", " No automatic position is sent.")
          : tr(" Nouvel essai au prochain envoi.", " New try at the next sending.")));
        return;
      }
      var v = remplir({ type: "position_automatique" }, p);
      var corps = new URLSearchParams();
      Object.keys(v).forEach(function (nom) { corps.set(nom, v[nom]); });
      window.fetch(auto.getAttribute("data-adresse"), { method: "POST", credentials: "same-origin", body: corps }).then(function (r) {
        if (r.status === 204) {
          if (infos) { infos.setAttribute("data-dernier", String(Math.floor(Date.now() / 1000))); majInfos(); }
          annoncer(tr("Dernière position automatique envoyée à ", "Last automatic position sent at ") + heure() + ".");
        } else if (r.status === 409 || r.status === 403 || r.status === 404) {
          window.clearInterval(minuterie);
          annoncer(tr("Positions automatiques arrêtées.", "Automatic positions stopped."));
        } else {
          annoncer(tr("Position non envoyée à ", "Position not sent at ") + heure() + tr(" : nouvel essai au prochain envoi.", ": new try at the next sending."));
        }
      }).catch(function () {
        annoncer(tr("Position non envoyée à ", "Position not sent at ") + heure() +
          tr(" (pas de connexion) : nouvel essai au prochain envoi.", " (no connection): new try at the next sending."));
      });
    });
  }

  minuterie = window.setInterval(envoyer, secondes * 1000);
}());
