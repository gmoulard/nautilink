// Serveur très chargé (D-461, RG-NAV-73) : sur 503 ou 429, attend Retry-After
// secondes (sinon 5 s, 15 s, 45 s), plus 0 à 25 % de hasard, au plus 5 minutes,
// puis réessaie (3 nouveaux essais), sans erreur pendant les essais. Mêmes
// valeurs que l'application mobile (D-460).
(function () {
  var PALIERS = [5, 15, 45];
  var ESSAIS = 3;
  var PLAFOND = 300000;

  function delai(essai, reponse) {
    var ra = reponse && reponse.headers ? parseInt(reponse.headers.get("Retry-After"), 10) : NaN;
    var base = ra > 0 ? ra : PALIERS[Math.min(essai, PALIERS.length - 1)];
    return Math.min(PLAFOND, Math.round(base * 1000 * (1 + Math.random() * 0.25)));
  }

  function surcharge(reponse) { return reponse.status === 503 || reponse.status === 429; }

  function envoyer(adresse, options, essai) {
    return window.fetch(adresse, options).then(function (reponse) {
      if (!surcharge(reponse) || essai >= ESSAIS) { return reponse; }
      return new Promise(function (suite) {
        window.setTimeout(suite, delai(essai, reponse));
      }).then(function () { return envoyer(adresse, options, essai + 1); });
    });
  }

  window.nlCharge = {
    delai: delai,
    fetch: function (adresse, options) { return envoyer(adresse, options, 0); }
  };
}());
