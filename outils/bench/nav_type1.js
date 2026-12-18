// Banc d'essai NAV_TYPE1 : un navigateur qui crée son compte (compte par
// défaut, sans e-mail), fait une navigation de 30 minutes (positions toutes les
// 5 minutes, 3 photos d'environ 1 Mo), demande le PDF de la navigation, puis
// supprime son compte. Lancement (Docker) :
//   docker run --rm -v "$PWD:/bench" -w /bench -e CIBLE=https://app.nautilink.org/nautilink/api grafana/k6 run nav_type1.js
// VUS et ITERATIONS : nombre de navigateurs en parallèle et de parcours (1 et 1 par défaut).
import http from 'k6/http';
import { check, fail } from 'k6';
import { Trend } from 'k6/metrics';
import crypto from 'k6/crypto';

const CIBLE = __ENV.CIBLE || 'https://app.nautilink.org/nautilink/api';
const API = `${CIBLE}/v1`;
const PHOTOS = [open('photo1.jpg', 'b'), open('photo2.jpg', 'b'), open('photo3.jpg', 'b')];

export const options = {
  scenarios: {
    nav_type1: {
      executor: 'shared-iterations',
      vus: Number(__ENV.VUS || 1),
      iterations: Number(__ENV.ITERATIONS || 1),
      maxDuration: '30m',
    },
  },
  summaryTrendStats: ['min', 'avg', 'med', 'p(95)', 'max'],
};

// Durée de chaque étape, en millisecondes.
const etapes = {};
for (const n of ['avertissement', 'creation_compte', 'nom', 'appareil', 'bateaux', 'association',
  'demarrage', 'position', 'photo_evenement', 'photo_fichier', 'fin', 'pdf', 'suppression_compte']) {
  etapes[n] = new Trend(`etape_${n}`, true);
}

function uuid() {
  const b = new Uint8Array(crypto.randomBytes(16));
  b[6] = (b[6] & 0x0f) | 0x40;
  b[8] = (b[8] & 0x3f) | 0x80;
  const h = Array.from(b, (x) => x.toString(16).padStart(2, '0')).join('');
  return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`;
}

// XFF=1 : adresse d'origine propre à chaque navigateur (X-Forwarded-For),
// seulement en appelant le conteneur du serveur directement, sans Caddy
// (tunnel SSH) : la limite de 5 comptes par défaut par adresse IP et par jour
// vaut alors par navigateur simulé.
function appel(etape, methode, url, corps, params, attendus) {
  const p = Object.assign({ tags: { etape } }, params);
  if (__ENV.XFF) {
    p.headers = Object.assign({}, p.headers, { 'X-Forwarded-For': `10.99.${__VU % 250}.${(__ITER % 250) + 1}` });
  }
  const r = http.request(methode, url, corps, p);
  etapes[etape].add(r.timings.duration);
  const ok = check(r, { [`${etape} ${attendus.join('/')}`]: (x) => attendus.includes(x.status) });
  if (!ok) {
    fail(`${etape} : HTTP ${r.status} ${String(r.body).slice(0, 300)}`);
  }
  return r;
}

const json = (jeton) => ({
  headers: Object.assign({ 'Content-Type': 'application/json' }, jeton ? { Authorization: `Bearer ${jeton}` } : {}),
});

function heure(minutesAvant) {
  return new Date(Date.now() - minutesAvant * 60000).toISOString();
}

export default function () {
  // 1. Compte par défaut (premier lancement de l'application, RG-CPT-18).
  const version = appel('avertissement', 'GET', `${API}/avertissement`, null, {}, [200]).json('version');
  const session = appel('creation_compte', 'POST', `${API}/comptes/par-defaut`,
    JSON.stringify({ avertissementVersion: version, langue: 'fr' }), json(), [201]).json();
  const jeton = session.jetonAcces;
  const p = json(jeton);
  appel('nom', 'PATCH', `${API}/compte`, JSON.stringify({ nom: `Banc NAV_TYPE1 ${__VU}-${__ITER}` }), p, [200]);

  // 2. Téléphone enregistré et associé au bateau « Mon bateau ».
  const appareilId = uuid();
  appel('appareil', 'PUT', `${API}/appareils/${appareilId}`,
    JSON.stringify({ plateforme: 'android', nom: 'Banc d\'essai', versionApplication: 'bench' }), p, [200]);
  const bateaux = appel('bateaux', 'GET', `${API}/bateaux`, null, p, [200]).json();
  const liste = Array.isArray(bateaux) ? bateaux : bateaux.bateaux;
  const bateauId = liste[0].id;
  appel('association', 'PUT', `${API}/bateaux/${bateauId}/telephone`, JSON.stringify({ appareilId }), p, [200]);

  // 3. Navigation de 30 minutes au large de Toulon.
  const navId = uuid();
  const pos = (i) => ({ latitude: 43.08 - i * 0.004, longitude: 5.93 + i * 0.006, precisionMetres: 8, heureAcquisition: heure(30 - i * 5) });
  appel('demarrage', 'PUT', `${API}/navigations/${navId}`, JSON.stringify({
    bateauId, appareilId, personnesABord: 2,
    debut: { id: uuid(), type: 'debut', heureAcquisition: heure(30), numeroOrdre: 1, position: pos(0), gpsDisponible: true, origine: 'android' },
  }), p, [200, 201]);
  let ordre = 2;
  for (let i = 1; i <= 5; i++) {
    const posId = uuid();
    appel('position', 'PUT', `${API}/navigations/${navId}/evenements/${posId}`, JSON.stringify({
      id: posId, type: 'position_automatique', heureAcquisition: pos(i).heureAcquisition, numeroOrdre: ordre++,
      position: pos(i), gpsDisponible: true, origine: 'android',
    }), p, [200, 201]);
    if (i <= 3) {
      const evId = uuid();
      const photo = PHOTOS[i - 1];
      appel('photo_evenement', 'PUT', `${API}/navigations/${navId}/evenements/${evId}`, JSON.stringify({
        id: evId, type: 'photo', heureAcquisition: pos(i).heureAcquisition, numeroOrdre: ordre++, position: pos(i),
        gpsDisponible: true, origine: 'android', texte: `Photo ${i}`,
        fichier: { typeMedia: 'image/jpeg', tailleOctets: photo.byteLength },
      }), p, [200, 201]);
      appel('photo_fichier', 'PUT', `${API}/fichiers/${evId}`, photo,
        { headers: { 'Content-Type': 'image/jpeg', Authorization: `Bearer ${jeton}` } }, [200, 204]);
    }
  }
  appel('fin', 'PUT', `${API}/navigations/${navId}/fin`, JSON.stringify({
    id: uuid(), type: 'fin', heureAcquisition: heure(0), numeroOrdre: ordre++, position: pos(6), gpsDisponible: true, origine: 'android',
  }), p, [200]);

  // 4. PDF de la navigation.
  const pdf = appel('pdf', 'GET', `${API}/navigations/${navId}/pdf`, null,
    { headers: { Authorization: `Bearer ${jeton}` }, responseType: 'binary', timeout: '120s' }, [200]);
  check(pdf, { 'pdf non vide': (x) => x.body && x.body.byteLength > 1000 });

  // 5. « Supprimer mon compte » : compte par défaut, corps vide (D-412).
  appel('suppression_compte', 'POST', `${API}/compte/suppression`, '{}', p, [204]);
}
