// SMS préremplis de l'Application web (RG-WEB-01, RG-SMS-12, D-411) : un
// lien « sms: » touché est déclaré au serveur, qui n'envoie plus ce SMS à
// ce numéro ; pas de déclaration pour le SOS (le serveur envoie toujours).
(function () {
  "use strict";
  var liste = document.querySelector(".sms-preremplis");
  if (!liste || !liste.getAttribute("data-navigation")) {
    return;
  }
  liste.addEventListener("click", function (e) {
    var a = e.target.closest("a[data-telephone]");
    if (!a) {
      return;
    }
    var f = new FormData();
    f.append("type", liste.getAttribute("data-type"));
    f.append("evenement", liste.getAttribute("data-evenement"));
    f.append("telephone", a.getAttribute("data-telephone"));
    fetch(liste.getAttribute("data-adresse"), { method: "POST", body: f, credentials: "same-origin", keepalive: true });
    a.classList.add("ouvert");
  });
})();
