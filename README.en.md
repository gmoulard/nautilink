# NautiLink

*Your sea, your safety, your story.*

[Français](README.md) · English

- **Website: <https://nautilink.org/en/>**
- **TechDoc: https://gmoulard.github.io/NautiLink-techDoc/**

NautiLink is a connected solution for recreational sailors: an Android app for the skipper on board (positions, logbook, SOS by text message), an equivalent iPhone app (prefilled text messages that you send yourself), and a Web App to follow, review and manage voyages with family and friends.

NautiLink is sponsored by the SRT ([srtoulon.fr](https://srtoulon.fr/)).

## What's new

- **Speed polar**: NautiLink computes the polar of each voyage and of the boat, over all its voyages: speed by true wind angle and wind strength, starboard and port tacks, in knots or % of wind, with sails and engine; “Live polar” during the voyage, even without network, and “Replay the polar” of a finished voyage, to fine-tune sail trim.
- **Speed & heading**: live GPS speed and course, full screen, compass, speed graph and heading curve, unit of your choice, night mode.
- **Mobile network coverage** (in preparation): from the Arcep maps and the phone's operator, coverage level in the overdue alert and the SOS e-mail, “Coverage” layer on the maps, map of network gaps actually met.
- **Roadlink**, NautiLink's twin app for outings on land (on foot, on skates, by bike…), the new name of Fil de Route: same server, same account, same friends and same subscription; under development ([repository](https://github.com/gmoulard/roadlink), D-386).

This repository holds the **functional specification**, the **presentation website**, the **server** (Go) and the **mobile app** (Flutter, Android and iPhone). The specification and the documents under `docs/` are written in French; this file is the English translation of [`README.md`](README.md), which takes precedence if they differ.

## Website and downloads

| | Address |
|---|---|
| **Presentation website** | **<https://nautilink.org/en/>** (French: <https://nautilink.org/index.html>) |
| Getting started: three steps, Web App | <https://nautilink.org/index.html#installer> |
| **Mobile app (Android, iPhone), latest version** | **<https://github.com/gmoulard/nautilink/releases/latest>** ([how to install](#download-and-install-the-mobile-app)) |
| Free version and subscription | <https://nautilink.org/index.html#tarifs> |
| Design proposals (11 mock-ups) | <https://nautilink.org/designs/> |
| Android and Web app mock-ups ("Rain radar" design) | <https://nautilink.org/designs/app.html> |
| Variants of the "Marine weather" design (10 mock-ups) | <https://nautilink.org/designs/meteo.html> |
| Safety at sea memo | <https://nautilink.org/index.html#securite> |
| Safety at sea memo, standalone page for the apps ([D-193](docs/07-decisions.md#d-193)) | <https://nautilink.org/memo.html> (English: <https://nautilink.org/en/memo.html>) |
| Frequently asked questions | <https://nautilink.org/index.html#faq> |
| About | <https://nautilink.org/index.html#a-propos> |
| Beta warning | <https://nautilink.org/index.html#avertissement> |
| Privacy policy | <https://nautilink.org/index.html#confidentialite> |

The website is a single page with sections ([D-192](docs/07-decisions.md#d-192)); the old addresses (`telecharger.html`, `abonnement.html`, `securite.html`, `faq.html`, `a-propos.html`, `avertissement.html`) still work and redirect to their section (`securite.html` to `memo.html`). The website no longer offers the app files or the V0 demo ([D-228](docs/07-decisions.md#d-228)): <https://nautilink.org/downloads/> and the old file addresses redirect to the GitHub Releases.

The iPhone app is on the App Store ([D-259](docs/07-decisions.md#d-259)); the Android app is in closed testing on Google Play, testers on request ([D-268](docs/07-decisions.md#d-268), [guide](docs/etudes/app-store.md)). The "AppIphoneIPA" workflow sends each IPA to App Store Connect, and "AppAndroidAPK" builds the AAB for Google Play. Four workflows ([D-214](docs/07-decisions.md#d-214)): "AppAndroidAPK" (APK) and "AppIphoneIPA" (IPA) on each change to `app/` on `main`, "webSite" (server image) on each change to `server/`, "vitrine" (GitHub Pages website) on each change to `site/` and at the end of "webSite". "AppAndroidAPK" and "AppIphoneIPA" publish the APK and the IPA of the same commit in the same GitHub release ([D-228](docs/07-decisions.md#d-228)). GitHub Pages must be enabled (Settings → Pages → Source: GitHub Actions). The "AppStoreSoumission" workflow submits a version to Apple's review ([D-269](docs/07-decisions.md#d-269), [D-273](docs/07-decisions.md#d-273)).

## Download and install the mobile app

The NautiLink iPhone app is on the [App Store](https://apps.apple.com/app/nautilink/id6840381632) ([D-259](docs/07-decisions.md#d-259)); the Android app is not yet publicly on Google Play. Each new version of the real app's code (connected to the production server) is published in the repository's [GitHub Releases](https://github.com/gmoulard/nautilink/releases) ([D-228](docs/07-decisions.md#d-228)); the most recent one is marked "Latest".

| File | Stable address (latest version) |
|---|---|
| Android (APK) | <https://github.com/gmoulard/nautilink/releases/latest/download/nautilink-android.apk> |
| iPhone (unsigned IPA) | <https://github.com/gmoulard/nautilink/releases/latest/download/nautilink-iphone.ipa> |
| SHA-256 checksums | <https://github.com/gmoulard/nautilink/releases/latest/download/SHA256SUMS.txt> |

**Version**: the release title gives the version and the build ("Application 0.5.22 (build 470)"), its notes the built commit. Each release also carries the same files under a name that includes the version and the short commit (`nautilink-android-<version>-<short commit>.apk` and `nautilink-iphone-<version>-<short commit>.ipa`, [D-214](docs/07-decisions.md#d-214), [D-290](docs/07-decisions.md#d-290)); older versions remain in the [list of releases](https://github.com/gmoulard/nautilink/releases). The app shows its version in the footer of every screen.

### Android

1. On the Android phone, open <https://github.com/gmoulard/nautilink/releases/latest/download/nautilink-android.apk>: the file downloads.
2. Open the downloaded file. Android asks you to allow your browser to install apps: tap "Settings", turn on "Allow from this source", then go back.
3. Tap "Install". Google Play Protect may warn that the app is unknown, because it is not published on Google Play: choose to install anyway if you trust this repository.
4. Open NautiLink and accept the warning.

NautiLink is signed with a fixed key ([D-145](docs/07-decisions.md#d-145)): a new version installs over the previous one, without losing the session or pending sends. Only exception: the first version signed with this key requires uninstalling the old one one last time.

### iPhone

The simplest way is the [App Store](https://apps.apple.com/app/nautilink/id6840381632). Without the App Store, you install NautiLink yourself from a computer (Windows or Mac), with your usual Apple Account: no paid account needed. The file is unsigned: a free installation tool on the computer signs it in your name with your Apple Account, as Apple requires.

1. On the computer, install [Sideloadly](https://sideloadly.io/) or [AltStore](https://altstore.io/) following their instructions. On Windows, they may also ask you to install iTunes and iCloud.
2. On the computer, download <https://github.com/gmoulard/nautilink/releases/latest/download/nautilink-iphone.ipa>.
3. Connect the iPhone to the computer with its cable, unlock it and tap "Trust" if the iPhone asks.
4. In the tool, choose the downloaded file, enter your Apple Account and its password, then start the installation.
5. On the iPhone, trust the developer: Settings, General, VPN & Device Management, tap your Apple Account, then "Trust".
6. If the iPhone asks, turn on Developer Mode: Settings, Privacy & Security, Developer Mode, then restart the iPhone.
7. Open NautiLink, accept the warning, then allow location "While Using the App": a started voyage continues with the screen off.

**Redo every 7 days.** With a free Apple Account, Apple limits the installation to 7 days: after that, NautiLink no longer opens. Reconnect the iPhone and redo the installation with the tool (AltStore can renew it by itself when the computer and the iPhone are on the same Wi-Fi). Remember to do it before going to sea.

A new version installs the same way, over the previous one. On iPhone, text messages open prefilled and you send them yourself. The number of apps installed this way is limited by Apple; these rules are Apple's and may change.

### Verify a file

The `SHA256SUMS.txt` file of each release gives the SHA-256 checksum of each of its files. It lets you check that the downloaded file is indeed the one built by the repository's workflows (`app/` folder), for example with `sha256sum nautilink-android.apk` (Linux), `shasum -a 256 nautilink-android.apk` (Mac) or `certutil -hashfile nautilink-android.apk SHA256` (Windows).

## Versions

Latest change of each component; the full history, in French, is in the "Versions" table of [`README.md`](README.md#versions).

| Component | Version | Latest major change |
|-----------|---------|---------------------|
| Server (API, Web App, administrator area) | 0.2.164 (API 0.2.53) | Public link and invitation tokens, SMTP, Octopush and Météo-France settings encrypted in the database (D-437); before: Weather sites added by a user reviewed by an administrator before joining the list (D-435); before: Sending limits for every account: 50 e-mails and 10 invitations a day, SOS never limited (D-434); before: A friend no longer sees a voyage's friends list (D-431); before: Phone taken over by another account only with its secret (D-429); before: GRIB2 weather file import removed (D-428); before: PDF map tiles kept in the database, downloads capped per OpenStreetMap tile usage policy (D-424); before: Web App: blue “Map” button, full-screen map with position and course (D-421); before: Web App “Speed & course”: big “Forecast wind” arrow on the compass, no more true wind rose, “Responsive” and “Back” buttons of equal width on one line (D-420); before: Push notification of an SOS raised outside a trip opens the boat's last trip (D-419); before: SOS position chosen on the map from the mobile app, server invitation SMS for the Web App; before: Web App: 90-day session, never cut during a trip in progress; Google or Apple account deleted by simple confirmation, sign-in screen after deletion (D-412); before: Web App: background warning banner without screen lock (D-417); “Speed & course”: Responsive/Steady/Mixed smoothing, speed graph, compass, full page; “Live polar”: geolocation points kept in the browser; before: Web App: menu like the apps', “My account”, “Boats”, “Trash”, “Forum” and “Rate NautiLink” at the top of “Settings” (D-416); before: Server: SOS sent by the server without waiting, server SMS for every type, “SOS position” from the apps, link to the trip in SMS, weather e-mail for Android, deletion of a Google or Apple account by simple confirmation (D-411, D-412); before: Web App: background trip study and catch-up sending; “Resume last trip”; page sends automatic positions alongside the phone; end proposal after 2 hours within 10 metres; “Weather files” list on the current trip (D-414); before: Web App: shared footer with links to Releases, workflow run and commit, skipper name below; language flags; boat deletion with two confirmations (D-413); before: Web App: “Delete my account” offered to a default account, without a password (RG-CPT-14, D-410); before: Web App: full-page “My position” with heading line, “Back” button of “Speed & heading”; before: Web App: blue “My position” button on the coverage map; before: Web App, coverage map: click to set a point, coordinates and coverage per network; before: Web App: night-mode button no longer over the timer, export buttons of equal width (RG-WEB-22); before: Support: team address `contact@nautilink.org` (RG-COM-09); before: Coverage: all Arcep networks (overseas, ZEOP) and “area unknown to Arcep” outside any map (D-395, D-396); before: True wind angle on “Speed & course” (TODO-6.59, D-394); before: Coverage: Orange by default when the operator is unknown (TODO-6.61, D-391); before: Polar: square drawn from 1 point (TODO-6.73, D-393); before: Same buttons on Web and mobile, export rows of equal width (TODO-6.69, RG-WEB-22, D-392); before: "Contribute to the network gaps map" setting in the Web "Settings" (TODO-6.62); before: Navigation coverage page and "Coverage" layer on its map (TODO-6.61); before: navigation screen buttons in the same order as on mobile (TODO-6.69); before: Web App: default account created on first opening, “Log in” instead of “Log out”, banner in “Settings” only, account kept aside or merged at login (D-412); before: Web App: pre-filled text messages on a phone (`sms:` links declared to the server), “SMS” boxes at start, web browser notifications (Web Push) (D-411, D-414); before: Server: SOS sent by the server without waiting, server SMS for every type, “SOS position” from the apps, link to the trip in SMS, weather e-mail for Android, deletion of a Google or Apple account by simple confirmation (D-411, D-412); before: Web App: background trip study and catch-up sending; “Resume last trip”; page sends automatic positions alongside the phone; end proposal after 2 hours within 10 metres; “Weather files” list on the current trip (D-414); before: Web App: shared footer with links to Releases, workflow run and commit, skipper name below; language flags; boat deletion with two confirmations (D-413); before: Web App: “Delete my account” offered to a default account, without a password (RG-CPT-14, D-410); before: Web App: full-page “My position” with heading line, “Back” button of “Speed & heading”; before: Web App: blue “My position” button on the coverage map; before: Web App, coverage map: click to set a point, coordinates and coverage per network; before: Web App: night-mode button no longer over the timer, export buttons of equal width (RG-WEB-22); before: Support: team address `contact@nautilink.org` (RG-COM-09); before: Coverage: all Arcep networks (overseas, ZEOP) and “area unknown to Arcep” outside any map (D-395, D-396); before: True wind angle on “Speed & course” (TODO-6.59, D-394); before: Coverage: Orange by default when the operator is unknown (TODO-6.61, D-391); before: Polar: square drawn from 1 point (TODO-6.73, D-393); before: Same buttons on Web and mobile, export rows of equal width (TODO-6.69, RG-WEB-22, D-392); before: "Contribute to the network gaps map" setting in the Web "Settings" (TODO-6.62); before: Navigation coverage page and "Coverage" layer on its map (TODO-6.61); before: navigation screen buttons in the same order as on mobile (TODO-6.69) |
| Mobile app (Android, iPhone) | 0.6.52 | Android: session tokens in the Keystore, preferences excluded from Google backup (D-432); before: Added weather site: message saying it awaits an administrator's acceptance (D-435); before: No more weather file import or list, nor “Forecast wind (GRIB)” line (D-428); before: Small trip map without buttons or legend, full screen on tap (D-422); before: Blue “Map” button, full-screen map with position and course (D-421); before: “Speed & course”: big “Forecast wind” arrow on the compass and one-line buttons; Météo-France wind shown without waiting after the trip starts; latest wind always on two lines, abbreviated when space is short (D-420); before: SOS position chosen on the map when GPS gives none; before: “Text messages sent by NautiLink” section on the trip detail screen, as on the Web; before: No more weather SMS, link to the trip in SMS, iPhone SOS without Internet and copy to the skipper always; before: “My data”, “Trash”, “Forum” and “Rate NautiLink” in “Settings”, Web footer with links, Google or Apple account deleted without signing in again, sign-in screen after deletion; before: Position chosen on the map without GPS, cause of a missing position, trip resumed without question, end proposed at 10 m, SOS without waiting for the GPS then “SOS position”; before: “Edit” of a finished trip with voice note, entry kept offline; trip detail in the Web's order (D-414); before: Android: minimum version 8.0 (API 26), as RG-AND-01 says (D-410); before: Coverage: overseas networks in “My phone's network” and “area unknown to Arcep” (D-395, D-396); before: True wind angle on “Speed & course” (TODO-5.92, D-394); before: Coverage: Orange by default when the operator is unknown (TODO-5.95, D-391); before: Polar: square drawn from 1 point (TODO-6.73, D-393); before: Same buttons on Web and mobile, export rows of equal width (TODO-6.69, RG-WEB-22, D-392); before: MMS removed: no more “Attach the photo as MMS” setting, the photo always goes by text message with its link (RG-SMS-05, D-388) ; before: “Contribute to the network gaps map” in “Settings” and “Network often missing” squares with the “Coverage” layer (RG-PRM-11, RG-NAV-60) ; before: Mobile network coverage on the voyage map: “Coverage” button, operator tiles kept 30 km around the departure, legend and Arcep source, late-arriving legs dashed (RG-NAV-58, RG-NAV-59) ; before: “My phone's network” in “Settings”: operator of the SIM card suggested on Android, chosen on iPhone, sent to the server with the device (RG-PRM-10, D-379) ; before: “Forecast waves (GRIB)” line under the forecast wind (RG-NAV-62, D-390); before: Latest Météo-France wind shown during the voyage (RG-NAV-56); Two-sided speed polar, “Engine”, “Sails”, “Wind” buttons, adjustable position frequency (D-372); GRIB2 weather file kept without network (D-383); “Live polar” with the phone GPS, even without network, “Replay the polar” (D-384); before: “Weather” logbook entry, written by the server when the wind changes (D-377); before: Speed polar under each trip log, GPS speed and course sent with automatic positions (D-371); before: Finished trip detail screen: “Export: CSV PDF GPX YAML” (D-370); before: Trip log: “Export: CSV PDF GPX YAML”, file offered to the phone's share sheet (D-369); before: “Speed & course”: full page, “GPS” and “Speed” bars, course curve, choice of unit, darker night mode (D-368); before: “Plan and subscription”: free sailing with no limit (D-367); before: Spanish, Italian and German (D-356); before: Server called at `app.nautilink.org` (Oracle machine, D-362); before: “SMS” unticked for every friend: no more trip text messages, copy included (D-361); before: Red warning on “Démarrer navigation” when the friend list is empty (D-359)|
| Presentation website | 0.0.45 | Privacy policy: network gaps map (RG-DON-04); before: Features: speed polar, “Speed & heading”, mobile network coverage (coming soon); Roadlink, the twin app, new name of Fil de Route (D-386); before: Pricing: free, with no time limit (D-367); before: Copy of messages to the skipper (D-361); before: Privacy policy: JSON export and GPX tracks from “My account” (RG-DON-02); before: Privacy policy updated (Octopush, RG-DON-02 retention periods, forum, `contact@nautilink.org`), pre-filled iPhone text messages (D-303); before: Positions sent every 5 minutes (D-342); before: Google Play links not yet active point to the “Install” section (D-332) |
| V0 demo | 0.0.1 (frozen, no longer published, D-228) | First demo, frozen at commit `8ac9c1a` |

Compatibility between these versions and history: [docs/09-versions.md](docs/09-versions.md).

## Documents

All documents are in French.

| File | Content |
|------|---------|
| [`docs/00-glossaire.md`](docs/00-glossaire.md) | Vocabulary shared by all documents. |
| [`docs/01-cahier-des-charges.md`](docs/01-cahier-des-charges.md) | Scope, architecture, features screen by screen. |
| [`docs/02-regles-metier.md`](docs/02-regles-metier.md) | Detailed rules numbered `RG-…`. **Takes precedence in case of discrepancy.** |
| [`docs/03-parcours-utilisateur.md`](docs/03-parcours-utilisateur.md) | Step-by-step journeys of the skipper and their friends. |
| [`docs/04-modele-economique.md`](docs/04-modele-economique.md) | Free sailing with no limit, subscription. |
| [`docs/05-identite-marque.md`](docs/05-identite-marque.md) | Name, tagline, logo, colours, typography, tone. |
| [`docs/06-questions-ouvertes.md`](docs/06-questions-ouvertes.md) | Everything not yet decided, numbered `Q-…`. |
| [`docs/07-decisions.md`](docs/07-decisions.md) | Log of decisions, numbered `D-…`. |
| [`docs/08-architecture.md`](docs/08-architecture.md) | Technical architecture: Flutter apps, Go server, PostgreSQL, files, emails, push notifications; decisions and proposals. |
| [`docs/09-versions.md`](docs/09-versions.md) | Versions of the server, the app and the website, build numbers, compatibility matrix. |
| [`docs/api/openapi.yaml`](docs/api/openapi.yaml) | Description of the server API (OpenAPI 3.1): each operation cites the `RG-…` rules it serves; validated ([D-115](docs/07-decisions.md#d-115)). |
| [`docs/todo/TODO.md`](docs/todo/TODO.md) | Roadmap: `TODO-x.y` actions, states, dependencies, acceptance criteria. |
| [`docs/todo/Todo-done.md`](docs/todo/Todo-done.md) | Completed and validated actions. |
| [`docs/todo/Todo-ithem-for-todo.md`](docs/todo/Todo-ithem-for-todo.md) | Requests noted in bulk, to be moved into the TODO. |
| [`docs/tests/scenarios-fonctionnels.md`](docs/tests/scenarios-fonctionnels.md) | Functional test scenarios `TS-…`, each with the `RG-…` rule it checks. |
| [`docs/etudes/sms-mms-android.md`](docs/etudes/sms-mms-android.md) | Study: sending SMS and MMS on Android, Google Play rules, possible approaches. |
| [`docs/etudes/sms-serveur.md`](docs/etudes/sms-serveur.md) | Study: text messages sent by the server, chosen provider (Octopush), other options (AWS, Twilio, Gammu, gateway phone), cost, server settings ([D-313](docs/07-decisions.md#d-313)). |
| [`docs/etudes/gps-arriere-plan-android.md`](docs/etudes/gps-arriere-plan-android.md) | Study: background GPS on Android, battery, manufacturers, resuming after a restart. |
| [`docs/etudes/autorisations-android.md`](docs/etudes/autorisations-android.md) | Study: Android permissions, versions concerned, Google Play rules, request flow. |
| [`docs/etudes/localisation-arriere-plan-iphone.md`](docs/etudes/localisation-arriere-plan-iphone.md) | Study: background location on iPhone, battery, App Store rules. |
| [`docs/etudes/notes-vocales.md`](docs/etudes/notes-vocales.md) | Study: voice notes, audio formats, duration, offline French transcription. |
| [`docs/etudes/meteofrance-connexion.md`](docs/etudes/meteofrance-connexion.md) | How-to: Météo-France API account and access codes, use by the server. |
| [`docs/etudes/offre-beta.md`](docs/etudes/offre-beta.md) | Study: beta offer, 20 free 10-year subscriptions (offer, flow, announcement on the website, channels, handling requests, tracking places, announcement messages and template replies, closing, risks). |
| [`docs/etudes/domaine-nautilink.md`](docs/etudes/domaine-nautilink.md) | Guide: DNS records of `nautilink.org`, GitHub Pages and pi-appliance settings, verification ("Vérifier le domaine" workflow, `outils/verifier-domaine.sh`). |
| [`docs/etudes/adresses-email.md`](docs/etudes/adresses-email.md) | Notice: email addresses of `nautilink.org` (`contact@`, `nautilink@`, `admin@`, `guillaume@`, `info@`), role of each, OVH settings. |
| [`docs/etudes/smartscreen-microsoft.md`](docs/etudes/smartscreen-microsoft.md) | Study: getting `nautilink.org` and `app.nautilink.org` re-evaluated by Microsoft Defender SmartScreen (likely causes, which dispute form to use, steps taken on 2026-12-10, next steps). |
| [`docs/etudes/nom-nautilink.md`](docs/etudes/nom-nautilink.md) | Study: availability of the NautiLink name, prior rights, domains, social networks. |
| [`docs/etudes/shom-cartes.md`](docs/etudes/shom-cartes.md) | Study: SHOM data on the Web App map, licences, WMTS service. |
| [`docs/etudes/versions-web.md`](docs/etudes/versions-web.md) | Study: several versions of the Web App, deployment and compatibility. |
| [`docs/etudes/couverture-reseau.md`](docs/etudes/couverture-reseau.md) | Study: mobile network coverage (Arcep maps) in overdue alerts, on maps and in the apps, phone operator; nothing coded yet. |
| [`docs/etudes/restauration-base.md`](docs/etudes/restauration-base.md) | Guide: unencrypted database backup on another Raspberry Pi, checked every night by a restore (`server/compose.sauvegarde.yaml`); bringing NautiLink back from a copy. |
| [`docs/etudes/compte-par-defaut.md`](docs/etudes/compte-par-defaut.md) | Study: account created by default, without a password (functional and technical impacts, safeguards against email abuse, questions; settled by D-265). |
| [`docs/etudes/app-store.md`](docs/etudes/app-store.md) | How-to, with table of contents: publishing the iPhone app on the App Store (identifier, App Store Connect, API key, workflow secrets, listing, review, website link) and the Android app on Google Play (account, signing key, AAB, declarations, in-app purchase, testing, production). |
| [`docs/etudes/differences-web-iphone-android.md`](docs/etudes/differences-web-iphone-android.md) | Study: 77 numbered differences (`DIF-nn`) between the Web application, the iPhone app and the Android app (platform, account, position and GPS, navigation, SMS, SOS, offline, exports, menus, permissions), and the document inconsistencies found while preparing it (D-410). |
| [`docs/etudes/etudeLook2dec/`](docs/etudes/etudeLook2dec/README.md) | Study of the mobile app's look (2026-12-05): assessment of 0.5.23, proposed evolution, 10 look proposals, interactive workshop; choice of 2026-12-05: [D-232](docs/07-decisions.md#d-232), light theme cancelled the same day ([D-243](docs/07-decisions.md#d-243)). |
| [`docs/textes/avertissement-beta.md`](docs/textes/avertissement-beta.md) | Text of the warning: beta version and liability. |
| [`docs/textes/conduite-apres-sos.md`](docs/textes/conduite-apres-sos.md) | Text of the "What to do now" screen: what to do after an SOS, in French and English (RG-SOS-24). |
| [`docs/assets/`](docs/assets/) | Logo and images; logo files (vector, variants, icons) in [`docs/assets/logo/`](docs/assets/logo/); Google Play listing screenshots in [`docs/assets/play-store/`](docs/assets/play-store/). |
| [`app/`](app/) | Flutter mobile app (Android, iPhone), see its [README](app/README.md). |
| [`server/`](server/) | Central Go server (API, Web App, administrator area), Docker image, `compose.oracle.yaml` for the Oracle Cloud machine (D-362; Pi configuration removed, D-427), see its [README](server/README.md). |
| [`site/`](site/) | Presentation website published on GitHub Pages (home, safety at sea memo, warning), by the "vitrine" workflow (`.github/workflows/vitrine.yml`). |

## Status of information

- **Decided**: written in the business rules or the specification, without reference to a question.
- **Open**: refers to a `Q-…` question; a "proposal" there is a suggestion, not validated.
- **Future evolution**: listed in §9 of the specification, without commitment.

## Licence

All rights reserved: see [`LICENSE`](LICENSE). Versions and compatibility of the components: [`docs/09-versions.md`](docs/09-versions.md).

To work on this repository with Claude Code, see [`CLAUDE.md`](CLAUDE.md).
