// Service worker de l'Application web (TODO-6.81, D-414) : affiche les
// notifications Web Push du serveur (SOS, début, fin, nouvelle photo,
// alerte de retard et sa fin), même page fermée ; un clic ouvre la page
// de la navigation.
self.addEventListener("push", function (e) {
  var m = {};
  try { m = e.data ? e.data.json() : {}; } catch (x) { m = { texte: e.data ? e.data.text() : "" }; }
  e.waitUntil(self.registration.showNotification(m.titre || "NautiLink", {
    body: m.texte || "",
    tag: m.type === "sos" ? undefined : m.type,
    requireInteraction: m.type === "sos" || m.type === "retard",
    data: { lien: m.lien || self.registration.scope }
  }));
});

self.addEventListener("notificationclick", function (e) {
  e.notification.close();
  var lien = (e.notification.data && e.notification.data.lien) || self.registration.scope;
  e.waitUntil(self.clients.matchAll({ type: "window", includeUncontrolled: true }).then(function (l) {
    for (var i = 0; i < l.length; i++) {
      if (l[i].url === lien && "focus" in l[i]) { return l[i].focus(); }
    }
    return self.clients.openWindow(lien);
  }));
});
