// Notifications du navigateur Internet (TODO-6.81, D-414) : « Activer »
// demande l'autorisation au moment où elle sert, abonne le navigateur
// Internet (service worker sw.js, clé VAPID du serveur) et envoie
// l'abonnement au serveur ; « Désactiver » le retire pour ce compte, et ne
// désabonne le navigateur Internet que s'il n'y reste aucun autre compte.
(function () {
  "use strict";
  var bloc = document.getElementById("notifications-navigateur");
  if (!bloc) {
    // Autres pages : l'abonnement déjà pris est renvoyé, pour que ce compte
    // devienne le dernier connecté sur ce navigateur Internet (RG-BAT-08).
    var script = document.currentScript;
    if (!script || !("serviceWorker" in navigator)) { return; }
    var racine = script.getAttribute("data-base");
    navigator.serviceWorker.getRegistration(racine + "/")
      .then(function (r) { return r && r.pushManager && r.pushManager.getSubscription(); })
      .then(function (ab) {
        if (ab) {
          fetch(racine + "/notifications-navigateur", { method: "POST", credentials: "same-origin",
            headers: { "Content-Type": "application/json" }, body: JSON.stringify(ab) });
        }
      });
    return;
  }
  var base = bloc.getAttribute("data-base"), cle = bloc.getAttribute("data-cle");
  var etat = bloc.querySelector("[data-etat]");
  var activer = bloc.querySelector("[data-activer]"), desactiver = bloc.querySelector("[data-desactiver]");
  function dire(id) {
    Array.prototype.forEach.call(etat.querySelectorAll("[data-texte]"), function (s) { s.hidden = s.getAttribute("data-texte") !== id; });
  }
  if (!("serviceWorker" in navigator) || !("PushManager" in window) || !("Notification" in window)) {
    dire("impossible");
    return;
  }
  function octets(b64) {
    var s = atob((b64 + "===".slice((b64.length + 3) % 4)).replace(/-/g, "+").replace(/_/g, "/"));
    var o = new Uint8Array(s.length);
    for (var i = 0; i < s.length; i++) { o[i] = s.charCodeAt(i); }
    return o;
  }
  function envoyer(chemin, ab) {
    return fetch(base + chemin, { method: "POST", credentials: "same-origin",
      headers: { "Content-Type": "application/json" }, body: JSON.stringify(ab) });
  }
  var inscription = navigator.serviceWorker.register(base + "/sw.js", { scope: base + "/" });
  function montrer(ab) {
    activer.hidden = !!ab;
    desactiver.hidden = !ab;
    dire(ab ? "actives" : (Notification.permission === "denied" ? "refusees" : "inactives"));
  }
  inscription.then(function (r) { return r.pushManager.getSubscription(); }).then(function (ab) {
    montrer(ab);
    if (ab) {
      envoyer("/notifications-navigateur", ab).then(function (r) { if (r.status === 200) { montrer(null); } });
    }
  });
  activer.addEventListener("click", function () {
    Notification.requestPermission().then(function (p) {
      if (p !== "granted") { montrer(null); return null; }
      return inscription.then(function (r) {
        return r.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: octets(cle) });
      }).then(function (ab) {
        return envoyer("/notifications-navigateur?activer=1", ab).then(function () { montrer(ab); });
      });
    }).catch(function () { dire("erreur"); });
  });
  desactiver.addEventListener("click", function () {
    inscription.then(function (r) { return r.pushManager.getSubscription(); }).then(function (ab) {
      if (!ab) { montrer(null); return null; }
      return envoyer("/notifications-navigateur/retrait", ab)
        .then(function (r) { return r.status === 204 ? ab.unsubscribe() : null; })
        .then(function () { montrer(null); });
    });
  });
})();
