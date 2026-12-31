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
  // D-446 : dalles de carte demandées au serveur NautiLink seulement.
  var dalles = (document.currentScript ? document.currentScript.src : "").replace(/\/static\/conduite\.js.*$/, "") + "/dalles";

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
  // de « causes ». Fin de navigation (rapide, RG-NAV-84) : 5 secondes au plus,
  // et une position de moins de 2 minutes suffit.
  function localiser(fini, rapide, age) {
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
    }, { enableHighAccuracy: true, timeout: rapide ? 5000 : 15000, maximumAge: age !== undefined ? age : rapide ? 120000 : 60000 });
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
          [dalles + "/osm", dalles + "/seamark"].forEach(function (base) {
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

  // Page ouverte sur un téléphone (iPhone, iPad, Android) : le serveur
  // renvoie vers les SMS préremplis à ouvrir et déclarer (RG-WEB-01,
  // D-411) ; sur un ordinateur, rien : le serveur envoie seul.
  var telephone = /Android|iPhone|iPad|iPod/.test(navigator.userAgent) ||
    (/Macintosh/.test(navigator.userAgent) && navigator.maxTouchPoints > 1);
  if (telephone) {
    Array.prototype.forEach.call(document.querySelectorAll('form[method="post"]'), function (form) {
      if (!champ(form, "declareSms")) {
        var i = document.createElement("input");
        i.type = "hidden";
        i.name = "declareSms";
        i.value = "1";
        form.appendChild(i);
      }
    });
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
      }, champ(form, "confirmation") !== null);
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
  // Heure réelle de la fin (D-454) : demandée seulement après la proposition
  // de terminer, proposée au début de l'immobilité (ms), modifiable ; nulle :
  // champ caché et non envoyé (fin à l'heure de l'envoi).
  function finReelle(ms) {
    var bloc = fenetre && fenetre.querySelector(".fin-reelle");
    if (!bloc) { return; }
    var champ = bloc.querySelector("input");
    bloc.hidden = ms === null;
    champ.disabled = ms === null;
    if (ms !== null) {
      var d = new Date(ms);
      champ.value = ("0" + d.getHours()).slice(-2) + ":" + ("0" + d.getMinutes()).slice(-2);
    }
  }
  if (terminer && fenetre && typeof fenetre.showModal === "function") {
    terminer.addEventListener("submit", function (ev) {
      ev.preventDefault();
      finReelle(null);
      fenetre.showModal();
    });
    Array.prototype.forEach.call(fenetre.querySelectorAll("[data-fermer]"), function (a) {
      a.addEventListener("click", function (ev) {
        ev.preventDefault();
        fenetre.close();
      });
    });
  }

  // « Est-ce une navigation longue ? » (RG-NAV-85) : ouverte à l'heure de la
  // question, page déjà ouverte comprise ; « Terminer la navigation » passe
  // par la fenêtre de confirmation habituelle.
  var longue = document.getElementById("question-longue");
  if (longue && typeof longue.showModal === "function") {
    if (longue.open) { longue.close(); longue.showModal(); }
    var guetterLongue = window.setInterval(function () {
      if (longue.open || Date.now() / 1000 < parseInt(longue.getAttribute("data-question"), 10)) { return; }
      window.clearInterval(guetterLongue);
      longue.showModal();
    }, 15000);
    longue.querySelector("[data-terminer-longue]").addEventListener("submit", function (ev) {
      if (!fenetre || typeof fenetre.showModal !== "function") { return; }
      ev.preventDefault();
      longue.close();
      finReelle(null);
      fenetre.showModal();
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
      // D-441 : sans zéros non significatifs (57 ; 4:05 ; 1:02:03).
      var h = Math.floor(s / 3600), m = Math.floor(s / 60) % 60, sec = s % 60;
      document.getElementById("chrono-valeur").textContent =
        h > 0 ? h + ":" + deuxChiffres(m) + ":" + deuxChiffres(sec) : m > 0 ? m + ":" + deuxChiffres(sec) : String(sec);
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
  // sans rien envoyer ; sans lissage, comme l'application mobile
  // (FiltreVitesseRoute, app/lib/reel/filtre_vitesse.dart, D-320), sans le
  // tri sur la précision de la vitesse, que le navigateur Internet ne donne
  // pas. Écran gardé allumé tant qu'il est ouvert, si le navigateur Internet
  // le permet (Screen Wake Lock).
  // Journal du GPS de la navigation en cours (RG-NAV-67, D-443,
  // static/journal-gps.js) : toutes les positions reçues tant que la page
  // de la navigation est ouverte, écrans fermés compris.
  var pageAuto = document.getElementById("positions-auto");
  var idNav = pageAuto ? ((pageAuto.getAttribute("data-adresse") || "").match(/navigations\/([^\/]+)\/position/) || [])[1] : null;
  var journal = idNav && window.NautiJournal ? window.NautiJournal : null;
  if (journal && geo && window.isSecureContext !== false) {
    geo.watchPosition(function (p) { journal.ajouter(idNav, p); }, function () {}, { enableHighAccuracy: true, maximumAge: 0 });
  }

  // « Vitesse & cap » et « Carte » sont des instruments de « Instruments »
  // (RG-NAV-73, D-20dec26-17:58-54) : ouverts et fermés par
  // static/instruments.js, par window.NautiInstruments.
  var instrumentsWeb = window.NautiInstruments = window.NautiInstruments || {};
  var ecranVitesse = document.getElementById("vitesse-cap");
  if (ecranVitesse) {
    (function () {
      var NOEUD = 1852 / 3600; // m/s
      var PEREMPTION_MS = 15000;
      var valeurVitesse = document.getElementById("vitesse-valeur");
      var valeurRoute = document.getElementById("route-valeur");
      var etat = document.getElementById("vitesse-etat");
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
      var filtres = [], histoire = [];
      var GRAPHE_MS = 2 * 3600 * 1000;
      var graphe = document.getElementById("vitesse-graphe");
      var heures = document.getElementById("vitesse-heures");
      var grapheRoute = document.getElementById("route-graphe");
      var boussole = document.getElementById("route-boussole");
      // Routes des dix dernières minutes, pour la courbe derrière la
      // boussole (D-368) ; vitesse et route mesurées par le GPS, pour les
      // barres « GPS ».
      var ROUTE_MS = 10 * 60 * 1000, histoireRoute = [], brut = { v: null, cap: null, t: null };
      // Dernière position du navigateur Internet, sans rejet ni filtre, pour
      // « GPS brut » (RG-NAV-44).
      var mesureBrute = null;
      function retenirBrut(p) {
        if (mesureBrute === null || p.timestamp > mesureBrute.timestamp) { mesureBrute = p; }
      }
      function ecrireBrut() {
        var frais = mesureBrute !== null && Date.now() - mesureBrute.timestamp <= PEREMPTION_MS;
        var c = frais ? mesureBrute.coords : {};
        var v = "—", cap = "—";
        if (typeof c.speed === "number" && c.speed >= 0) {
          v = (c.speed / NOEUD * UNITES[choixUnite.value]).toFixed(1);
          if (!anglais) { v = v.replace(".", ","); }
        }
        if (typeof c.heading === "number" && c.heading >= 0) { cap = ("00" + Math.round(c.heading) % 360).slice(-3); }
        document.getElementById("vitesse-brute").textContent = v;
        document.getElementById("route-brute").textContent = cap;
      }
      function nouveauFiltre() { return { nord: null, est: null, heure: null, route: false }; }

      function degres(rad) { return (rad * 180 / Math.PI + 360) % 360; }

      // Dernière position telle quelle, sans lissage ni tri (RG-NAV-44).
      function ajouter(p) {
        var c = p.coords;
        if (f.heure !== null && p.timestamp <= f.heure) { return; }
        if (typeof c.speed !== "number" || !(c.speed >= 0)) { return; }
        var cap = typeof c.heading === "number" && c.heading >= 0 && !(c.heading === 0 && c.speed === 0) ? c.heading : null;
        var rad = cap === null ? 0 : cap * Math.PI / 180;
        brut = { v: c.speed, cap: cap, t: p.timestamp };
        f.nord = c.speed * Math.cos(rad);
        f.est = c.speed * Math.sin(rad);
        f.heure = p.timestamp;
        f.route = cap !== null;
      }

      // Flèche du vent prévu sur la boussole (RG-NAV-44, D-420) : du centre
      // vers le degré d'où vient le dernier vent reçu (relu avec la page),
      // « Vent prévu » dans la légende ; sans vent, ni l'une ni l'autre.
      function afficherVent() {
        var v = document.querySelector("#vent-donnees [data-direction]");
        var fleche = document.getElementById("vent-fleche");
        var legende = document.getElementById("legende-vent");
        if (!fleche) { return; }
        fleche.style.visibility = v ? "visible" : "hidden";
        if (legende) { legende.hidden = !v; }
        if (v) { fleche.setAttribute("transform", "rotate(" + Number(v.getAttribute("data-direction")) + ")"); }
      }

      // « — » tant qu'aucune mesure n'est retenue ou si la dernière a plus
      // de 15 s ; route masquée sous 0,3 nœud.
      function vitesseDe(g) { return Math.sqrt(g.nord * g.nord + g.est * g.est) / NOEUD * UNITES[choixUnite.value]; }
      function routeDe(g) { return g.route ? degres(Math.atan2(g.est, g.nord)) : null; }
      function texteVitesse(g) { var v = vitesseDe(g).toFixed(1); return anglais ? v : v.replace(".", ","); }
      function ecrire(zone, textes) { zone.textContent = textes[0]; }
      function choisis() { return filtres; }

      // Graphe de la vitesse filtrée (D-333) : depuis l'ouverture de
      // l'écran, sur deux heures au plus ; courbe coupée sans mesure.
      function dessinerGraphe() {
        if (!graphe) { return; }
        var maintenant = Date.now();
        while (histoire.length && maintenant - histoire[0].t > GRAPHE_MS) { histoire.shift(); }
        var debut = histoire.length ? histoire[0].t : maintenant, duree = Math.max(maintenant - debut, 60000);
        var max = 1;
        histoire.forEach(function (h) { if (h.v) { max = Math.max(max, h.v[0]); } });
        var traces = [0];
        var d = traces.map(function () { return ""; });
        traces.forEach(function (k, n) {
          var leve = true;
          histoire.forEach(function (h) {
            if (!h.v) { leve = true; return; }
            var x = (h.t - debut) / duree * largeurCourbe(graphe), y = 1000 - h.v[k] / (max * 1.1) * 1000;
            d[n] += (leve ? "M" : "L") + x.toFixed(1) + "," + y.toFixed(1);
            leve = false;
          });
        });
        var chemins = graphe.querySelectorAll("path");
        for (var i = 0; i < chemins.length; i++) {
          chemins[i].setAttribute("d", d[i] || "");
        }
        var frais = f.heure !== null && maintenant - f.heure <= PEREMPTION_MS;
        barre(graphe, "barre-vitesse", frais ? vitesseDe(f) / (max * 1.1) : null, BARRE_PX);
        barre(graphe, "barre-vitesse-gps", frais && brut.v !== null ? brut.v / NOEUD * UNITES[choixUnite.value] / (max * 1.1) : null, BARRE_PX / 2);
        ecrireHeures(debut, duree, largeurCourbe(graphe) / 10);
      }

      // Largeur de la courbe dans le graphe (sur 1000) : la place des
      // barres est laissée à droite, comme dans l'application (D-368).
      function largeurCourbe(svg) {
        return 1000 - (BARRE_PX + 8) / Math.max(1, svg.getBoundingClientRect().width) * 1000;
      }

      // Petite barre horizontale au bord droit d'un graphe, à la hauteur
      // [part] (0 en bas, 1 en haut), longue de [px] pixels ; « GPS » deux
      // fois plus courte (D-368, BarreVitesse de l'application).
      var BARRE_PX = 46;
      function barre(svg, id, part, px) {
        var b = document.getElementById(id);
        if (!b) { return; }
        b.style.visibility = part === null || !isFinite(part) ? "hidden" : "visible";
        var y = (1000 - Math.min(1, Math.max(0, part || 0)) * 1000).toFixed(1);
        var longueur = px / Math.max(1, svg.getBoundingClientRect().width) * 1000;
        b.setAttribute("x1", (1000 - longueur).toFixed(1));
        b.setAttribute("x2", "1000");
        b.setAttribute("y1", y);
        b.setAttribute("y2", y);
      }

      // Heures rondes en hh:mm sous le graphe de la vitesse (D-333), quatre
      // au plus : toutes les 5, 10, 15 ou 30 minutes, ou toutes les heures.
      function ecrireHeures(debut, duree, pourcent) {
        if (!heures) { return; }
        var pas = [5, 10, 15, 30, 60].map(function (m) { return m * 60000; }).filter(function (p) { return duree / p <= 4; })[0] || 3600000;
        var textes = [];
        for (var t = Math.ceil(debut / pas) * pas; t <= debut + duree; t += pas) {
          var x = (t - debut) / duree * pourcent;
          if (x > 4 && x < pourcent - 4) { textes.push('<span style="left:' + x.toFixed(1) + '%">' + hhmm(t) + "</span>"); }
        }
        heures.innerHTML = textes.join("");
      }

      // Route déroulée près de [avant] : sans saut au passage du nord.
      function derouler(r, avant) { return avant === null ? r : avant + ((r - avant + 540) % 360 - 180); }

      // Bas et haut de l'axe de la route pour les routes déroulées, en
      // nombres ronds (echelleRoute de l'application, D-368).
      function echelleRoute(rs) {
        if (!rs.length) { return [0, 360]; }
        var bas = Math.min.apply(null, rs) - 2, haut = Math.max.apply(null, rs) + 2;
        var pas = [10, 20, 30, 45, 90, 180].filter(function (p) { return (haut - bas) / p <= 5; })[0] || Math.ceil((haut - bas) / 5 / 360) * 360;
        return [Math.floor(bas / pas) * pas, Math.ceil(haut / pas) * pas];
      }

      // Courbe de la route des dix dernières minutes derrière la boussole
      // (D-368) : routes déroulées (pas de saut au nord), axe ajusté à
      // leur étendue ; barres « Route » (filtrée) et « GPS » (mesurée) à
      // droite.
      function dessinerRoute(r) {
        if (!grapheRoute) { return; }
        var maintenant = Date.now();
        histoireRoute.push({ t: maintenant, r: r });
        while (histoireRoute.length && maintenant - histoireRoute[0].t > ROUTE_MS) { histoireRoute.shift(); }
        var avantR = null, points = [];
        histoireRoute.forEach(function (h) {
          if (h.r === null) { points.push(null); return; }
          avantR = derouler(h.r, avantR);
          points.push({ t: h.t, r: avantR });
        });
        var rs = points.filter(Boolean).map(function (p) { return p.r; });
        var axe = echelleRoute(rs), etendue = axe[1] - axe[0];
        function part(x) { return (x - axe[0]) / etendue; }
        var d = "", leve = true;
        points.forEach(function (p) {
          if (!p) { leve = true; return; }
          d += (leve ? "M" : "L") + ((1 - (maintenant - p.t) / ROUTE_MS) * largeurCourbe(grapheRoute)).toFixed(1) + "," + (1000 - part(p.r) * 1000).toFixed(1);
          leve = false;
        });
        grapheRoute.querySelector("path").setAttribute("d", d);
        var frais = f.heure !== null && maintenant - f.heure <= PEREMPTION_MS;
        var dernier = rs.length ? rs[rs.length - 1] : null;
        barre(grapheRoute, "barre-route", r === null ? null : part(derouler(r, dernier)), BARRE_PX);
        barre(grapheRoute, "barre-route-gps", frais && brut.cap !== null && f.route ? part(derouler(brut.cap, dernier)) : null, BARRE_PX / 2);
      }

      // Boussole fixe, nord en haut, pointe rouge sur la route ; en
      function pointer(id, route) {
        var p = boussole && boussole.querySelector(id);
        if (!p) { return; }
        p.style.visibility = route === null ? "hidden" : "visible";
        p.setAttribute("transform", "rotate(" + (route === null ? 0 : route) + ")");
      }

      // Route sous « Route » et sur la boussole : celle du GPS, ou le cap
      // « Compas » (RG-NAV-90, static/boussole.js). Les courbes gardent la
      // route du GPS.
      function ecrireCap() {
        f = filtres[0];
        var frais = f && f.heure !== null && Date.now() - f.heure <= PEREMPTION_MS;
        var route = frais ? routeDe(f) : null;
        var c = window.NautiBoussole ? window.NautiBoussole.choisir(Date.now(), frais ? vitesseDe(f) / UNITES[choixUnite.value] : null, route) : { cap: route, mention: null };
        ecrire(valeurRoute, [c.cap === null ? "—" : ("00" + Math.round(c.cap) % 360).slice(-3)]);
        pointer("#pointe-reactif", c.cap);
        var mention = document.getElementById("route-mention");
        var ecran = document.getElementById("instruments");
        if (mention && ecran) {
          mention.hidden = !c.mention;
          mention.textContent = c.mention ? ecran.getAttribute(c.mention === "brut" ? "data-compas-brut" : "data-compas") : "";
        }
      }

      // « — » tant qu'aucune mesure n'est retenue ou si la dernière a plus
      // de 15 s ; route masquée sous 0,3 nœud.
      function afficher() {
        ecrireBrut();
        f = filtres[0];
        var vus = choisis();
        if (f.heure === null || Date.now() - f.heure > PEREMPTION_MS) {
          ecrire(valeurVitesse, ["—"]);
          ecrireCap();
          afficherVent();
          histoire.push({ t: Date.now(), v: null });
          dessinerGraphe();
          dessinerRoute(null);
          return;
        }
        ecrire(valeurVitesse, vus.map(texteVitesse));
        ecrireCap();
        afficherVent();
        histoire.push({ t: Date.now(), v: [vitesseDe(filtres[0])] });
        dessinerGraphe();
        dessinerRoute(routeDe(filtres[0]));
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
        filtres = [nouveauFiltre()];
        f = filtres[0];
        histoire = [];
        histoireRoute = [];
        // Historiques refaits avec les positions de la navigation
        // (RG-NAV-67) : le graphe part de son début, deux heures au plus.
        var ms = journal ? journal.mesures(idNav) : [];
        mesureBrute = null;
        if (ms.length) {
          retenirBrut(journal.position(ms[ms.length - 1]));
          var k = 0, t = Math.max(ms[0][0], Date.now() - GRAPHE_MS - 60000);
          var tous = function (x) {
            var p = journal.position(x);
            for (var i = 0; i < filtres.length; i++) { f = filtres[i]; ajouter(p); }
          };
          for (; t < Date.now(); t += 1000) {
            while (k < ms.length && ms[k][0] <= t) { tous(ms[k++]); }
            var vieille = filtres[0].heure === null || t - filtres[0].heure > PEREMPTION_MS;
            histoire.push({ t: t, v: vieille ? null : [vitesseDe(filtres[0])] });
            if (Date.now() - t <= ROUTE_MS) { histoireRoute.push({ t: t, r: vieille ? null : routeDe(filtres[0]) }); }
          }
          while (k < ms.length) { tous(ms[k++]); }
          f = filtres[0];
        }
        ecranVitesse.classList.remove("une-seule");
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
            etat.textContent = "";
            retenirBrut(p);
            for (var i = 0; i < filtres.length; i++) { f = filtres[i]; ajouter(p); }
            afficher();
          }, function (e) {
            var c = e && e.code;
            etat.textContent = causes[c === 1 ? "refusee" : c === 3 ? "delai" : "systeme"];
          }, { enableHighAccuracy: true, maximumAge: 0 });
        }
        horloge = window.setInterval(afficher, 1000);
        garderAllume();
        if (!ecranVitesse.classList.contains("dans-instruments")) { retour.focus(); }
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
      // Toucher une moitié l'affiche seule en pleine page ; de nouveau,
      // retour aux deux moitiés (D-368).
      Array.prototype.forEach.call(ecranVitesse.querySelectorAll(".moitie"), function (m) {
        m.addEventListener("click", function (ev) {
          if (ev.target.closest("select")) { return; }
          var seule = !m.classList.contains("seule");
          Array.prototype.forEach.call(ecranVitesse.querySelectorAll(".moitie"), function (x) { x.classList.remove("seule"); });
          m.classList.toggle("seule", seule);
          ecranVitesse.classList.toggle("une-seule", seule);
        });
      });
      ecranVitesse.addEventListener("keydown", function (ev) {
        if (ev.key === "Escape") { fermer(); }
      });
      instrumentsWeb.vitesse = { ouvrir: ouvrir, fermer: fermer, ecran: ecranVitesse, cap: ecrireCap };
      // Vitesse et route sans lissage (RG-NAV-44), reprises par « Rose » et
      // « Courbes » (RG-NAV-74, RG-NAV-75).
      instrumentsWeb.filtre = {
        nouveau: nouveauFiltre,
        ajouter: function (g, p) {
          var garde = f;
          f = g;
          ajouter(p);
          f = garde;
        },
        noeuds: function (g) { return g.nord === null ? null : Math.sqrt(g.nord * g.nord + g.est * g.est) / NOEUD; },
        route: function (g) { return g.nord === null ? null : routeDe(g); },
        perime: function (g, t) { return g.heure === null || t - g.heure > PEREMPTION_MS; },
        facteur: function () { return UNITES[choixUnite.value]; },
        unite: function () { var o = choixUnite.options[choixUnite.selectedIndex]; return o ? o.textContent : ""; },
        mesures: function () { return journal ? journal.mesures(idNav) : []; },
        position: function (x) { return journal.position(x); }
      };
    }());
  }

  // « Carte » plein écran (RG-NAV-65, D-421) : tuiles OpenStreetMap et
  // OpenSeaMap sans bibliothèque (comme couverture.js), point bleu de la
  // position du navigateur Internet, trait rouge vers le cap qui sort de
  // l'écran (rien à l'arrêt) ; carte qui suit la position, nord en haut ;
  // + et −, molette, deux doigts ; « Retour » en bas à droite.
  var ecranCarte = document.getElementById("carte-cap");
  if (ecranCarte && navigator.geolocation) {
    (function () {
      var T = 256, ZMIN = 3, ZMAX = 18, z = 13, pos = null, centre = null, cap = null, prec = null, suivi = null;
      var vitesse = null, heure = 0, depart = null;
      var mention = document.getElementById("carte-cap-mention");
      var fond = document.getElementById("carte-cap-fond");
      var trait = document.getElementById("carte-cap-trait");
      var ligne = trait.querySelector("line");
      var trajet = document.getElementById("carte-cap-trajet").querySelector("polyline");
      var point = document.getElementById("carte-cap-point");
      var attente = document.getElementById("carte-cap-attente");
      function px(la, lo, zz) {
        var n = T * Math.pow(2, zz), s = Math.sin(la * Math.PI / 180);
        return [(lo + 180) / 360 * n, (0.5 - Math.log((1 + s) / (1 - s)) / (4 * Math.PI)) * n];
      }
      // Couverture du réseau du téléphone (RG-NAV-65) : calque hachuré de
      // static/couverture-calque.js, masqué à l'ouverture.
      var boutonCouv = document.getElementById("carte-cap-couverture");
      var couvVue = false, couvPrevue = false;
      function redessinerCouv() {
        if (couvPrevue) { return; }
        couvPrevue = true;
        requestAnimationFrame(function () { couvPrevue = false; if (!ecranCarte.hidden) { dessiner(); } });
      }
      if (boutonCouv) {
        if (!window.nlCalqueCouverture) { boutonCouv.hidden = true; }
        boutonCouv.addEventListener("click", function () {
          couvVue = !couvVue;
          boutonCouv.setAttribute("aria-pressed", couvVue ? "true" : "false");
          dessiner();
        });
      }
      // RG-NAV-82 : point de destination, un seul, gardé tant que l'onglet
      // reste ouvert.
      var CLE_POINT = "nautilink.pointDestination", destination = null;
      try {
        var lu = JSON.parse(window.sessionStorage.getItem(CLE_POINT));
        if (lu && typeof lu[0] === "number" && typeof lu[1] === "number") { destination = lu; }
      } catch (e) { /* aucun point */ }
      var traitDest = document.getElementById("carte-cap-destination");
      var drapeau = document.getElementById("carte-cap-drapeau");
      var etiquette = document.getElementById("carte-cap-etiquette");
      var boutonPoint = document.getElementById("carte-cap-point-destination");
      var anglais = document.documentElement.lang === "en";
      function poser(p) {
        destination = p;
        try {
          if (p) { window.sessionStorage.setItem(CLE_POINT, JSON.stringify(p)); } else { window.sessionStorage.removeItem(CLE_POINT); }
        } catch (e) { /* gardé le temps de la page */ }
        dessiner();
      }
      // Coordonnées d'un point de l'écran, et cap et distance par le grand cercle.
      function lieu(x, y) {
        var c = px(centre[0], centre[1], z), n = T * Math.pow(2, z);
        var gx = c[0] - ecranCarte.clientWidth / 2 + x, gy = c[1] - ecranCarte.clientHeight / 2 + y;
        var m = Math.PI - 2 * Math.PI * gy / n;
        return [180 / Math.PI * Math.atan(0.5 * (Math.exp(m) - Math.exp(-m))), gx / n * 360 - 180];
      }
      function etiquetteDe(a, b) {
        var r = Math.PI / 180, p1 = a[0] * r, p2 = b[0] * r, dp = p2 - p1, dl = (b[1] - a[1]) * r;
        var h = Math.sin(dp / 2) * Math.sin(dp / 2) + Math.cos(p1) * Math.cos(p2) * Math.sin(dl / 2) * Math.sin(dl / 2);
        var milles = 2 * 6371000 * Math.asin(Math.min(1, Math.sqrt(h))) / 1852;
        var cap = (Math.atan2(Math.sin(dl) * Math.cos(p2), Math.cos(p1) * Math.sin(p2) - Math.sin(p1) * Math.cos(p2) * Math.cos(dl)) / r + 360) % 360;
        var unite = "kn";
        try { unite = window.localStorage.getItem("nautilink.uniteVitesse") || "kn"; } catch (e) { /* milles */ }
        var d = unite === "mph" ? [milles * 1852 / 1609.344, "mi"] : unite === "km/h" || unite === "m/s" ? [milles * 1.852, "km"] : [milles, "M"];
        var t = d[0].toFixed(1);
        return (Math.round(cap) % 360) + "° · " + (anglais ? t : t.replace(".", ",")) + " " + d[1];
      }
      // Route à la voile (RG-NAV-89) : calculée par le serveur, redemandée
      // quand le point change, après 0,2 mille ou 5 minutes.
      var routeSvg = document.getElementById("carte-cap-route");
      var routeInfos = document.getElementById("carte-cap-route-infos");
      var route = null, routeCle = null, routeDe = null, routeLe = 0, routeNumero = 0, routeAttente = null;
      function direRoute(texte) { routeInfos.textContent = texte; routeInfos.hidden = !texte; }
      function texte(k) { return routeSvg.getAttribute("data-" + k) || ""; }
      function resumeRoute(r) {
        var dec = function (v) { var t = v.toFixed(1); return anglais ? t : t.replace(".", ","); };
        var unite = "kn";
        try { unite = window.localStorage.getItem("nautilink.uniteVitesse") || "kn"; } catch (e) { /* milles */ }
        var d = unite === "mph" ? dec(r.milles * 1852 / 1609.344) + " mi" : unite === "km/h" || unite === "m/s" ? dec(r.milles * 1.852) + " km" : dec(r.milles) + " M";
        var m = r.dureeMinutes, duree = m >= 60 ? Math.floor(m / 60) + " h " + ("0" + m % 60).slice(-2) : m + " min";
        return texte("titre") + " : " + d + " · " + duree + " · " + texte("virements") + " : " + r.virements + "\n" +
          texte(r.polaire === "bateau" ? "bateau" : "type") + "\n" +
          texte("vent") + " : " + Math.round(r.vent.noeuds) + " kn, " + r.vent.directionDegres + "°\n" + texte("fonds");
      }
      function loinDe(a, b) {
        var dla = (b[0] - a[0]) * 60, dlo = (b[1] - a[1]) * 60 * Math.cos(a[0] * Math.PI / 180);
        return Math.hypot(dla, dlo) > 0.2;
      }
      function demanderRoute() {
        if (!routeSvg) { return; }
        if (!destination || !pos) {
          route = null; routeCle = null; routeNumero++;
          window.clearTimeout(routeAttente);
          direRoute("");
          return;
        }
        var cle = destination[0].toFixed(5) + "," + destination[1].toFixed(5);
        if (cle === routeCle && Date.now() - routeLe < 300000 && !loinDe(routeDe, pos)) { return; }
        if (cle !== routeCle) { route = null; direRoute(texte("calcul")); }
        routeCle = cle; routeDe = pos.slice(); routeLe = Date.now();
        var n = ++routeNumero;
        window.clearTimeout(routeAttente);
        // Attente : le drapeau qu'on glisse ne lance pas un calcul par pixel.
        routeAttente = window.setTimeout(function () {
          var q = "?latitude=" + routeDe[0].toFixed(5) + "&longitude=" + routeDe[1].toFixed(5) +
            "&versLatitude=" + destination[0].toFixed(5) + "&versLongitude=" + destination[1].toFixed(5);
          fetch(routeSvg.getAttribute("data-route") + q, { credentials: "same-origin", headers: { Accept: "application/json" } })
            .then(function (r) { if (!r.ok) { throw new Error(r.status); } return r.json(); })
            .then(function (r) {
              if (n !== routeNumero) { return; }
              route = r.statut === "ok" ? r.points : null;
              direRoute(r.statut === "ok" ? resumeRoute(r) : texte(r.statut));
              dessiner();
            })
            .catch(function () {
              if (n !== routeNumero) { return; }
              route = null;
              direRoute(texte("erreur"));
              routeLe = Date.now() - 270000; // nouvel essai au plus tôt dans 30 secondes
              dessiner();
            });
        }, 800);
      }
      function dessinerRoute(ox, oy) {
        if (!routeSvg) { return; }
        // Le trait direct s'efface derrière la route, sinon il la cacherait.
        traitDest.style.opacity = route ? "0.3" : "";
        routeSvg.querySelector("polyline").setAttribute("points", route && pos ? route.map(function (p) {
          var r = px(p[0], p[1], z);
          return (r[0] - ox).toFixed(1) + "," + (r[1] - oy).toFixed(1);
        }).join(" ") : "");
      }
      function dessinerDestination(ox, oy) {
        demanderRoute();
        dessinerRoute(ox, oy);
        var libelle = destination ? boutonPoint.dataset.retirer : boutonPoint.dataset.poser;
        boutonPoint.textContent = destination ? "✕" : "⚑";
        boutonPoint.setAttribute("aria-label", libelle);
        boutonPoint.title = libelle;
        var montre = !!(destination && pos);
        traitDest.style.display = montre ? "" : "none";
        drapeau.hidden = etiquette.hidden = !montre;
        if (!montre) { return; }
        var a = px(pos[0], pos[1], z), b = px(destination[0], destination[1], z);
        var x1 = a[0] - ox, y1 = a[1] - oy, x2 = b[0] - ox, y2 = b[1] - oy;
        var l = traitDest.querySelector("line");
        l.setAttribute("x1", x1); l.setAttribute("y1", y1); l.setAttribute("x2", x2); l.setAttribute("y2", y2);
        drapeau.style.left = x2 + "px";
        drapeau.style.top = y2 + "px";
        etiquette.style.left = (x1 + x2) / 2 + "px";
        etiquette.style.top = (y1 + y2) / 2 + "px";
        etiquette.textContent = etiquetteDe(pos, destination);
      }
      function dessiner() {
        var w = ecranCarte.clientWidth, h = ecranCarte.clientHeight;
        attente.hidden = !!pos;
        point.hidden = !pos;
        fond.textContent = "";
        if (!pos) { trait.style.display = "none"; dessinerDestination(0, 0); return; }
        // D-442 : la carte reste sur son centre ; « Recentrer » la ramène sur la position.
        if (!centre) { centre = pos.slice(); }
        var c = px(centre[0], centre[1], z), ox = c[0] - w / 2, oy = c[1] - h / 2;
        var q = px(pos[0], pos[1], z), qx = q[0] - ox, qy = q[1] - oy;
        var n = Math.pow(2, z);
        [dalles + "/osm/", dalles + "/seamark/"].forEach(function (base) {
          for (var x = Math.floor(ox / T); x * T < ox + w; x++) {
            for (var y = Math.max(0, Math.floor(oy / T)); y * T < oy + h && y < n; y++) {
              var img = document.createElement("img");
              img.src = base + z + "/" + (((x % n) + n) % n) + "/" + y + ".png";
              img.alt = "";
              img.style.left = (x * T - ox) + "px";
              img.style.top = (y * T - oy) + "px";
              img.addEventListener("error", function () { this.style.visibility = "hidden"; });
              fond.appendChild(img);
            }
          }
        });
        if (couvVue && window.nlCalqueCouverture) {
          var cv = window.nlCalqueCouverture(ecranCarte.dataset.base, ecranCarte.dataset.op, ecranCarte.dataset.couleur, ox, oy, w, h, z, redessinerCouv);
          cv.style.position = "absolute";
          cv.style.left = cv.style.top = "0";
          fond.appendChild(cv);
        }
        point.style.left = qx + "px";
        point.style.top = qy + "px";
        dessinerDestination(ox, oy);
        // Trajet déjà fait pendant la navigation (RG-NAV-68).
        var pts = (journal ? journal.mesures(idNav) : []).map(function (x) {
          var r = px(x[1], x[2], z);
          return (r[0] - ox).toFixed(1) + "," + (r[1] - oy).toFixed(1);
        });
        pts.push(qx.toFixed(1) + "," + qy.toFixed(1));
        trajet.setAttribute("points", pts.length > 1 ? pts.join(" ") : "");
        depart = [qx, qy, w, h];
        dessinerTrait();
      }
      // Trait du cap : même choix que les autres instruments (RG-NAV-90).
      function dessinerTrait() {
        var frais = Date.now() - heure <= 15000, route = frais ? cap : null;
        var choisi = window.NautiBoussole ? window.NautiBoussole.choisir(Date.now(), frais ? vitesse : null, route) : { cap: cap, mention: null };
        var ecran = document.getElementById("instruments");
        if (mention && ecran) {
          mention.hidden = !choisi.mention || !pos;
          mention.textContent = choisi.mention ? ecran.getAttribute(choisi.mention === "brut" ? "data-compas-brut" : "data-compas") : "";
        }
        if (!depart || !pos || choisi.cap === null) { trait.style.display = "none"; return; }
        trait.style.display = "";
        var a = choisi.cap * Math.PI / 180, L = 2 * (depart[2] + depart[3]);
        ligne.setAttribute("x1", depart[0]);
        ligne.setAttribute("y1", depart[1]);
        ligne.setAttribute("x2", depart[0] + Math.sin(a) * L);
        ligne.setAttribute("y2", depart[1] - Math.cos(a) * L);
      }
      function zoomer(dz) { z = Math.max(ZMIN, Math.min(ZMAX, z + dz)); dessiner(); }
      function recevoir(p) {
        var c = p.coords, m = { t: p.timestamp, la: c.latitude, lo: c.longitude };
        pos = [m.la, m.lo];
        heure = Date.now();
        vitesse = typeof c.speed === "number" && c.speed >= 0 ? c.speed * 3600 / 1852 : null;
        if (typeof c.speed === "number" && c.speed >= 0) {
          cap = typeof c.heading === "number" && c.heading >= 0 && !(c.heading === 0 && c.speed === 0) ? c.heading : null;
          prec = null;
        } else if (prec && m.t - prec.t >= 10000) {
          var p1 = prec.la * Math.PI / 180, p2 = m.la * Math.PI / 180, dl = (m.lo - prec.lo) * Math.PI / 180;
          var d = 6371000 * Math.hypot(p2 - p1, dl * Math.cos((p1 + p2) / 2));
          var v = d / ((m.t - prec.t) / 1000) * 3600 / 1852;
          vitesse = v;
          cap = v >= 0.5 ? (Math.atan2(Math.sin(dl) * Math.cos(p2), Math.cos(p1) * Math.sin(p2) - Math.sin(p1) * Math.cos(p2) * Math.cos(dl)) * 180 / Math.PI + 360) % 360 : null;
          prec = m;
        } else if (!prec) { prec = m; }
        dessiner();
      }
      function fermer() {
        if (suivi !== null) { navigator.geolocation.clearWatch(suivi); suivi = null; }
        ecranCarte.hidden = true;
      }
      function ouvrirLaCarte() {
        ecranCarte.hidden = false;
        dessiner();
        if (suivi === null) {
          suivi = navigator.geolocation.watchPosition(recevoir, function () {}, { enableHighAccuracy: true, maximumAge: 0 });
        }
      }
      document.getElementById("carte-cap-retour").addEventListener("click", fermer);
      document.getElementById("carte-cap-recentrer").addEventListener("click", function () { if (pos) { centre = pos.slice(); dessiner(); } });
      document.getElementById("carte-cap-plus").addEventListener("click", function () { zoomer(1); });
      // RG-NAV-82 : bouton drapeau (poser au centre ou retirer), double clic
      // ou clic maintenu sur la carte, drapeau glissé.
      boutonPoint.addEventListener("click", function () {
        if (destination) { poser(null); } else if (centre) { poser(centre.slice()); }
      });
      var maintien = null, depart = null, deplace = false;
      function ailleurs(e) { return !(e.target.closest && e.target.closest("button, a, .destination")); }
      function poserSous(e) {
        if (!centre) { return; }
        var r = ecranCarte.getBoundingClientRect();
        poser(lieu(e.clientX - r.left, e.clientY - r.top));
      }
      function lacherMaintien() { window.clearTimeout(maintien); maintien = null; }
      ecranCarte.addEventListener("contextmenu", function (e) { if (ailleurs(e)) { e.preventDefault(); } });
      ecranCarte.addEventListener("dblclick", function (e) { if (ailleurs(e)) { poserSous(e); } });
      ecranCarte.addEventListener("pointerdown", function (e) {
        lacherMaintien();
        if (!e.isPrimary || !ailleurs(e)) { return; }
        depart = { x: e.clientX, y: e.clientY };
        maintien = window.setTimeout(function () { glisse = null; poserSous(e); }, 500);
      });
      drapeau.addEventListener("pointerdown", function (e) {
        e.preventDefault();
        deplace = true;
        drapeau.setPointerCapture(e.pointerId);
      });
      drapeau.addEventListener("pointermove", function (e) {
        if (!deplace) { return; }
        var r = ecranCarte.getBoundingClientRect();
        poser(lieu(e.clientX - r.left, e.clientY - r.top));
      });
      ["pointerup", "pointercancel"].forEach(function (n) {
        window.addEventListener(n, function () { deplace = false; lacherMaintien(); });
      });
      window.addEventListener("pointermove", function (e) {
        if (maintien && Math.hypot(e.clientX - depart.x, e.clientY - depart.y) > 6) { lacherMaintien(); }
      });
      // Déplacement de la carte au doigt ou à la souris (D-442).
      var glisse = null;
      fond.parentNode.addEventListener("pointerdown", function (e) {
        if (!ailleurs(e)) { return; }
        if (centre) { glisse = { x: e.clientX, y: e.clientY, c: px(centre[0], centre[1], z) }; }
      });
      window.addEventListener("pointerup", function () { glisse = null; });
      window.addEventListener("pointermove", function (e) {
        if (!glisse || ecranCarte.hidden) { return; }
        var n = T * Math.pow(2, z), gx = glisse.c[0] - (e.clientX - glisse.x), gy = glisse.c[1] - (e.clientY - glisse.y);
        var m = Math.PI - 2 * Math.PI * gy / n;
        centre = [180 / Math.PI * Math.atan(0.5 * (Math.exp(m) - Math.exp(-m))), gx / n * 360 - 180];
        dessiner();
      });
      document.getElementById("carte-cap-moins").addEventListener("click", function () { zoomer(-1); });
      ecranCarte.addEventListener("keydown", function (e) { if (e.key === "Escape") { fermer(); } });
      var dernier = 0;
      ecranCarte.addEventListener("wheel", function (e) {
        e.preventDefault();
        var t = Date.now();
        if (t - dernier < 300) { return; }
        dernier = t;
        zoomer(e.deltaY < 0 ? 1 : -1);
      }, { passive: false });
      var doigts = {}, ecart0 = null;
      function ecart() {
        var l = Object.keys(doigts).map(function (k) { return doigts[k]; });
        return l.length === 2 ? Math.hypot(l[0].x - l[1].x, l[0].y - l[1].y) : null;
      }
      fond.addEventListener("pointerdown", function (e) { doigts[e.pointerId] = { x: e.clientX, y: e.clientY }; ecart0 = ecart(); });
      fond.addEventListener("pointermove", function (e) {
        if (!doigts[e.pointerId]) { return; }
        doigts[e.pointerId] = { x: e.clientX, y: e.clientY };
        var d = ecart();
        if (d === null || ecart0 === null) { return; }
        if (d > ecart0 * 1.4) { zoomer(1); ecart0 = d; } else if (d < ecart0 / 1.4) { zoomer(-1); ecart0 = d; }
      });
      ["pointerup", "pointercancel"].forEach(function (n) {
        fond.addEventListener(n, function (e) { delete doigts[e.pointerId]; ecart0 = ecart(); });
      });
      window.addEventListener("resize", function () { if (!ecranCarte.hidden) { dessiner(); } });
      instrumentsWeb.carte = { ouvrir: ouvrirLaCarte, fermer: fermer, ecran: ecranCarte, cap: dessinerTrait };
    }());
  }

  var auto = document.getElementById("positions-auto");
  var secondes = auto ? parseInt(auto.getAttribute("data-frequence"), 10) : 0;
  if (!auto || !window.fetch || !window.URLSearchParams || !(secondes > 0)) {
    return;
  }
  var texte = auto.textContent;
  var minuterie;

  // Proposition de terminer (RG-NAV-24, D-414) : 2 heures sans s'éloigner
  // de plus de 10 mètres d'après les positions de la page : « Terminer la
  // navigation » (fenêtre de confirmation habituelle) ou « Continuer » (la
  // proposition revient après 2 nouvelles heures) ; jamais de fin d'office.
  var proposer = document.getElementById("proposer-fin");
  var ancre = null;
  var DUREE_IMMOBILE = 2 * 3600 * 1000, ECART_IMMOBILE = 10;
  function metres(a, b) {
    var r = Math.PI / 180, la1 = a.latitude * r, la2 = b.latitude * r;
    var dla = la2 - la1, dlo = (b.longitude - a.longitude) * r;
    var h = Math.sin(dla / 2) * Math.sin(dla / 2) + Math.cos(la1) * Math.cos(la2) * Math.sin(dlo / 2) * Math.sin(dlo / 2);
    return 2 * 6371000 * Math.asin(Math.min(1, Math.sqrt(h)));
  }
  function surveiller(p) {
    if (!proposer || typeof proposer.showModal !== "function") { return; }
    var c = p.coords, maintenant = Date.now();
    if (!ancre || metres(ancre, c) > ECART_IMMOBILE) {
      ancre = { latitude: c.latitude, longitude: c.longitude, depuis: maintenant };
      return;
    }
    if (maintenant - ancre.depuis >= DUREE_IMMOBILE && !proposer.open) {
      proposer.showModal();
    }
  }
  if (proposer) {
    proposer.querySelector("[data-continuer]").addEventListener("click", function () {
      if (ancre) { ancre.depuis = Date.now(); }
      proposer.close();
    });
    proposer.querySelector("[data-terminer]").addEventListener("click", function () {
      proposer.close();
      if (fenetre && typeof fenetre.showModal === "function") {
        finReelle(ancre ? ancre.depuis : Date.now());
        fenetre.showModal();
      } else if (terminer) { terminer.submit(); }
    });
  }

  function annoncer(s) {
    auto.textContent = texte ? texte + " " + s : s;
  }

  var acquisition = false;
  function envoyer() {
    if (acquisition) { return; }
    acquisition = true;
    localiser(function (p, erreur) {
      acquisition = false;
      if (!p) {
        annoncer(causes[erreur] + (erreur === "refusee" || erreur === "http"
          ? tr(" Aucune position automatique n'est envoyée.", " No automatic position is sent.")
          : tr(" Nouvel essai au prochain envoi.", " New try at the next sending.")));
        return;
      }
      surveiller(p);
      var v = remplir({ type: "position_automatique" }, p);
      var corps = new URLSearchParams();
      Object.keys(v).forEach(function (nom) { corps.set(nom, v[nom]); });
      window.fetch(auto.getAttribute("data-adresse"), { method: "POST", credentials: "same-origin", body: corps }).then(function (r) {
        if (r.status === 204) {
          if (infos) { infos.setAttribute("data-dernier", String(Math.floor(Date.now() / 1000))); majInfos(); }
          annoncer(tr("Dernière position automatique envoyée à ", "Last automatic position sent at ") + heure() + ".");
        } else if (r.status === 503 || r.status === 429) {
          // D-456 : serveur chargé, la position est renvoyée après le délai demandé.
          var ra = parseInt(r.headers.get("Retry-After"), 10);
          var ms = Math.min(ra > 0 ? ra * 1000 : 10000, 300000) * (1 + Math.random() * 0.25);
          annoncer(tr("Serveur très chargé, nouvel essai dans ", "Server very busy, new try in ") + Math.round(ms / 1000) + " s.");
          window.setTimeout(function () { window.fetch(auto.getAttribute("data-adresse"), { method: "POST", credentials: "same-origin", body: corps }); }, ms);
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
    }, false, Math.min(60000, secondes * 500));
  }

  // Arrière-plan (RG-WEB-05, D-414, étude navigation-web-arriere-plan.md) :
  // les navigateurs Internet retardent les minuteries d'un onglet caché
  // (au plus une par minute) ; l'envoi part donc dès que l'échéance est
  // passée, vérifiée toutes les 15 secondes, et dès que la page revient au
  // premier plan.
  var dernierEnvoi = Date.now();
  function echeance() {
    // Marge : la minuterie n'est pas exacte à la milliseconde.
    if (Date.now() - dernierEnvoi >= secondes * 1000 - 250) {
      dernierEnvoi = Date.now();
      envoyer();
    }
  }
  minuterie = window.setInterval(echeance, Math.min(15, secondes) * 1000);
  document.addEventListener("visibilitychange", function () {
    if (document.visibilityState === "visible") { echeance(); }
  });
}());
