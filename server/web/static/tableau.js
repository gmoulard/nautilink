// Tableaux de l'espace administrateur (« Utilisateurs », « Bateaux », D-336) :
// chaque colonne se trie par le bouton de son en-tête (croissant, puis
// décroissant) et se filtre par le champ placé dessous ; un filtre garde les
// lignes dont la colonne contient le texte saisi, sans tenir compte des
// majuscules ni des accents. Type de tri d'une colonne : data-tri de son
// en-tête (« texte » par défaut, « nombre », « date », « non ») ; valeur
// triée : data-valeur de la cellule, sinon son texte.
(function () {
  function normaliser(t) {
    return t.normalize("NFD").replace(/[̀-ͯ]/g, "").toLowerCase().trim();
  }
  document.querySelectorAll("table.triable").forEach(function (table) {
    var tete = table.tHead.rows[0];
    var corps = table.tBodies[0];
    var lignes = Array.prototype.slice.call(corps.rows);
    lignes.forEach(function (l, i) { l.dataset.ordre = i; });
    var filtres = [];
    var tri = { colonne: -1, sens: 1 };

    function valeur(l, c) {
      var cel = l.cells[c];
      if (!cel) return "";
      return cel.dataset.valeur !== undefined ? cel.dataset.valeur : cel.textContent;
    }
    function trier() {
      var c = tri.colonne;
      var type = tete.cells[c].dataset.tri || "texte";
      lignes.sort(function (a, b) {
        var va = valeur(a, c).trim(), vb = valeur(b, c).trim(), r;
        // Valeurs vides (« — ») toujours à la fin.
        var videA = va === "" || va === "—", videB = vb === "" || vb === "—";
        if (videA || videB) {
          r = videA === videB ? 0 : (videA ? 1 : -1);
          return r || a.dataset.ordre - b.dataset.ordre;
        }
        if (type === "nombre") r = parseFloat(va) - parseFloat(vb);
        else if (type === "date") r = va < vb ? -1 : (va > vb ? 1 : 0);
        else r = va.localeCompare(vb, "fr", { sensitivity: "base", numeric: true });
        return r * tri.sens || a.dataset.ordre - b.dataset.ordre;
      });
      lignes.forEach(function (l) { corps.appendChild(l); });
      Array.prototype.forEach.call(tete.cells, function (th, i) {
        var b = th.querySelector("button.tri");
        if (!b) return;
        if (i === c) {
          th.setAttribute("aria-sort", tri.sens > 0 ? "ascending" : "descending");
          b.textContent = tri.sens > 0 ? "▲" : "▼";
        } else {
          th.removeAttribute("aria-sort");
          b.textContent = "↕";
        }
      });
    }
    function filtrer() {
      var actifs = filtres.map(function (f) { return f ? normaliser(f.value) : ""; });
      var vues = 0;
      lignes.forEach(function (l) {
        var garde = actifs.every(function (t, c) {
          return t === "" || normaliser(l.cells[c] ? l.cells[c].textContent : "").indexOf(t) >= 0;
        });
        l.hidden = !garde;
        if (garde) vues++;
      });
      compte.textContent = vues === lignes.length ? lignes.length + " ligne(s)" : vues + " ligne(s) sur " + lignes.length;
    }

    var rangee = table.tHead.insertRow();
    rangee.className = "filtres";
    Array.prototype.forEach.call(tete.cells, function (th, c) {
      var td = document.createElement("td");
      rangee.appendChild(td);
      if (th.dataset.tri === "non") { filtres.push(null); return; }
      var nom = th.textContent.trim();
      var b = document.createElement("button");
      b.type = "button";
      b.className = "tri";
      b.textContent = "↕";
      b.title = "Trier par « " + nom + " »";
      b.setAttribute("aria-label", b.title);
      b.addEventListener("click", function () {
        tri.sens = tri.colonne === c ? -tri.sens : 1;
        tri.colonne = c;
        trier();
      });
      th.appendChild(b);
      var champ = document.createElement("input");
      champ.type = "search";
      champ.placeholder = "Filtrer";
      champ.setAttribute("aria-label", "Filtrer par « " + nom + " »");
      champ.addEventListener("input", filtrer);
      td.appendChild(champ);
      filtres.push(champ);
    });
    var compte = document.createElement("p");
    compte.className = "aide";
    compte.setAttribute("aria-live", "polite");
    (table.closest(".defilement") || table).insertAdjacentElement("afterend", compte);
    filtrer();
  });
})();
