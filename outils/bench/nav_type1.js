// Banc d'essai NAV_TYPE1 : un navigateur qui crée son compte (compte par
// défaut, sans e-mail), fait une navigation de 30 minutes (positions toutes les
// 5 minutes, 3 photos d'environ 1 Mo), demande le PDF de la navigation, puis
// supprime son compte. Lancement (Docker) :
//   docker run --rm -v "$PWD:/bench" -w /bench -e CIBLE=https://app.nautilink.org/nautilink/api grafana/k6 run nav_type1.js
// VUS et ITERATIONS : nombre de navigateurs en parallèle et de parcours (1 et 1 par défaut).
// Par vagues : VAGUES=12 PAR_VAGUE=10 INTERVALLE=10 lance 10 navigateurs toutes
// les 10 s, 12 fois (120 parcours). PHOTOS=0 : parcours sans photo.
// CIBLES : plusieurs adresses séparées par des virgules (une par tunnel SSH),
// réparties entre les navigateurs simulés (k6 : VU n vers la n % nombre-ième).
// DISPERSER=1 : chaque navigateur navigue à un endroit et dans une direction
// qui lui sont propres, sur les côtes de France (sinon tous au large de Toulon) ;
// DISPERSER=rade : de même, mais tous dans la rade de Toulon.
// Débit constant : DEBIT=100 PERIODE=2s DUREE=400s lance 100 parcours toutes
// les 2 s, répartis régulièrement, pendant 400 s, en réutilisant les
// navigateurs simulés qui ont fini (MAX_VUS au plus en même temps, 3 000 par
// défaut ; parcours non lancés faute de navigateur libre : dropped_iterations).
import http from 'k6/http';
import exec from 'k6/execution';
import { check, fail } from 'k6';
import { Trend } from 'k6/metrics';
import crypto from 'k6/crypto';

const CIBLES = (__ENV.CIBLES || __ENV.CIBLE || 'https://app.nautilink.org/nautilink/api').split(',').map((c) => c.trim());
let API = `${CIBLES[0]}/v1`;
const AVEC_PHOTOS = __ENV.PHOTOS !== '0';
const PHOTOS = AVEC_PHOTOS ? [open('photo1.jpg', 'b'), open('photo2.jpg', 'b'), open('photo3.jpg', 'b')] : [];

function scenarios() {
  if (__ENV.DEBIT) {
    return {
      debit: {
        executor: 'constant-arrival-rate',
        rate: Number(__ENV.DEBIT),
        timeUnit: __ENV.PERIODE || '1s',
        duration: __ENV.DUREE || '60s',
        preAllocatedVUs: Number(__ENV.PREALLOUES || 500),
        maxVUs: Number(__ENV.MAX_VUS || 3000),
        gracefulStop: '120s',
      },
    };
  }
  const vagues = Number(__ENV.VAGUES || 0);
  if (!vagues) {
    return {
      nav_type1: {
        executor: 'shared-iterations',
        vus: Number(__ENV.VUS || 1),
        iterations: Number(__ENV.ITERATIONS || 1),
        maxDuration: '30m',
      },
    };
  }
  const s = {};
  for (let i = 0; i < vagues; i++) {
    s[`vague_${String(i + 1).padStart(2, '0')}`] = {
      executor: 'per-vu-iterations',
      vus: Number(__ENV.PAR_VAGUE || 10),
      iterations: 1,
      startTime: `${i * Number(__ENV.INTERVALLE || 10)}s`,
      maxDuration: '30m',
    };
  }
  return s;
}

export const options = {
  scenarios: scenarios(),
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

// Numéro du parcours dans l'essai, toutes vagues confondues (0, 1, 2…).
function numeroParcours() {
  const m = /^vague_(\d+)$/.exec(exec.scenario.name);
  if (!m) {
    return exec.scenario.iterationInTest;
  }
  const vague = Number(m[1]) - 1;
  return vague * Number(__ENV.PAR_VAGUE || 10) + exec.scenario.iterationInTest;
}

// XFF=1 : adresse d'origine propre à chaque navigateur (X-Forwarded-For),
// seulement en appelant le conteneur du serveur directement, sans Caddy
// (tunnel SSH) : la limite de 5 comptes par défaut par adresse IP et par jour
// vaut alors par navigateur simulé.
function appel(etape, methode, url, corps, params, attendus) {
  const p = Object.assign({ tags: { etape } }, params);
  if (__ENV.XFF) {
    // Une adresse par parcours ; XFF_RESEAU (deuxième octet) sépare les essais.
    const n = numeroParcours();
    p.headers = Object.assign({}, p.headers,
      { 'X-Forwarded-For': `10.${__ENV.XFF_RESEAU || 99}.${(n / 250 | 0) % 256}.${(n % 250) + 1}` });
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

// Zones de mer (latitude, longitude du coin sud-ouest, étendue en degrés).
const ZONES = [
  [42.60, 3.20, 0.60, 1.20], // golfe du Lion
  [42.70, 5.00, 0.35, 2.00], // Provence, côte d'Azur
  [41.40, 8.20, 1.30, 0.30], // ouest de la Corse
  [45.50, -1.90, 1.50, 0.50], // golfe de Gascogne
  [46.60, -3.00, 0.80, 0.70], // Bretagne sud
  [48.90, -4.40, 0.30, 1.20], // Manche ouest
  [49.40, -1.00, 0.30, 1.50], // baie de Seine
];

// Nombre pseudo-aléatoire de 0 à 1, fixe pour un parcours et un rang.
function hasard(n, rang) {
  const x = Math.sin((n + 1) * 12.9898 + rang * 78.233) * 43758.5453;
  return x - Math.floor(x);
}

// Point de départ et pas de chaque position (cap propre au navigateur).
// Rade de Toulon (petite et grande rade), pas plus courts.
const RADE = [43.080, 5.915, 0.022, 0.060];

function trajet(n) {
  if (!__ENV.DISPERSER) {
    return { lat: 43.08, lon: 5.93, dlat: -0.004, dlon: 0.006 };
  }
  const rade = __ENV.DISPERSER === 'rade';
  const z = rade ? RADE : ZONES[n % ZONES.length];
  const pas = rade ? 0.25 : 1;
  const cap = hasard(n, 3) * 2 * Math.PI;
  return { lat: z[0] + hasard(n, 1) * z[2], lon: z[1] + hasard(n, 2) * z[3], dlat: pas * 0.007 * Math.cos(cap), dlon: pas * 0.009 * Math.sin(cap) };
}

export default function () {
  // Un tunnel par navigateur simulé : ses connexions restent sur le même.
  API = `${CIBLES[exec.vu.idInTest % CIBLES.length]}/v1`;
  // 1. Compte par défaut (premier lancement de l'application, RG-CPT-18).
  const version = appel('avertissement', 'GET', `${API}/avertissement`, null, {}, [200]).json('version');
  const session = appel('creation_compte', 'POST', `${API}/comptes/par-defaut`,
    JSON.stringify({ avertissementVersion: version, langue: 'fr' }), json(), [201]).json();
  const jeton = session.jetonAcces;
  const p = json(jeton);
  appel('nom', 'PATCH', `${API}/compte`, JSON.stringify({ nom: `Banc NAV_TYPE1 ${__ENV.XFF_RESEAU || ''}-${numeroParcours()}` }), p, [200]);

  // 2. Téléphone enregistré et associé au bateau « Mon bateau ».
  const appareilId = uuid();
  appel('appareil', 'PUT', `${API}/appareils/${appareilId}`,
    JSON.stringify({ plateforme: 'android', nom: 'Banc d\'essai', versionApplication: 'bench' }), p, [200]);
  const bateaux = appel('bateaux', 'GET', `${API}/bateaux`, null, p, [200]).json();
  const liste = Array.isArray(bateaux) ? bateaux : bateaux.bateaux;
  const bateauId = liste[0].id;
  appel('association', 'PUT', `${API}/bateaux/${bateauId}/telephone`, JSON.stringify({ appareilId }), p, [200]);

  // 3. Navigation de 30 minutes (au large de Toulon, ou propre au navigateur
  // avec DISPERSER=1).
  const navId = uuid();
  const t = trajet(numeroParcours());
  const pos = (i) => ({ latitude: t.lat + i * t.dlat, longitude: t.lon + i * t.dlon, precisionMetres: 8, heureAcquisition: heure(30 - i * 5) });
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
    if (AVEC_PHOTOS && i <= 3) {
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
