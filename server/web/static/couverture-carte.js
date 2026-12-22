// Couverture de l'opérateur du téléphone sur la carte d'une navigation
// (RG-NAV-58, D-21dec26-12:06-873) : quand le petit bouton vert est
// enfoncé, le serveur pose sur le <svg class="carte"> les attributs
// data-couv-* ; ce script y insère le calque hachuré de la carte publique
// (static/couverture-calque.js, RG-NAV-64) sous forme d'une <image>, placée
// sous le tracé. La carte est relue en direct (static/navigation.js) : le
// calque est reposé après chaque relecture.
(function () {
  'use strict';
  if (!window.nlCalqueCouverture) { return; }
  var NS = 'http://www.w3.org/2000/svg';
  function dessiner(svg, image) {
    var v = svg.viewBox.baseVal;
    var cv = window.nlCalqueCouverture(svg.getAttribute('data-couv-base'), svg.getAttribute('data-couv-op'),
      svg.getAttribute('data-couv-couleur'), parseFloat(svg.getAttribute('data-couv-x0')), parseFloat(svg.getAttribute('data-couv-y0')),
      Math.round(v.width), Math.round(v.height), parseInt(svg.getAttribute('data-couv-zoom'), 10), svg.nlRedessiner);
    image.setAttribute('href', cv.toDataURL());
  }
  function poser(svg) {
    if (svg.querySelector('image.couverture-calque')) { return; }
    var image = document.createElementNS(NS, 'image');
    image.setAttribute('class', 'couverture-calque');
    image.setAttribute('x', '0');
    image.setAttribute('y', '0');
    image.setAttribute('width', svg.viewBox.baseVal.width);
    image.setAttribute('height', svg.viewBox.baseVal.height);
    var avant = svg.querySelector('image.trous, polyline.trace, circle.point');
    svg.insertBefore(image, avant);
    var attente = false;
    svg.nlRedessiner = function () { // une dalle est arrivée : redessin groupé
      if (attente) { return; }
      attente = true;
      window.setTimeout(function () { attente = false; if (image.parentNode) { dessiner(svg, image); } }, 50);
    };
    dessiner(svg, image);
  }
  function appliquer() {
    Array.prototype.forEach.call(document.querySelectorAll('svg.carte[data-couv-op]'), poser);
  }
  appliquer();
  if (window.MutationObserver) {
    new MutationObserver(appliquer).observe(document.body, { childList: true, subtree: true });
  }
}());
