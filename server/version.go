package main

import "fmt"

// Version, numéro de build et commit du serveur (D-128, docs/09-versions.md),
// posés à la construction par l'image Docker :
//
//	-ldflags "-X main.version=0.0.1 -X main.build=12 -X main.commit=<sha>"
//
// version vient de server/VERSION ; build est le numéro d'exécution du
// workflow « webSite » ; commit est le SHA complet construit.
var (
	version = "dev"
	build   = "local"
	commit  = ""
	// execution : identifiant de l'exécution du workflow « webSite » qui a
	// construit l'image (lien du build du pied de page, RG-WEB-24).
	execution = ""
)

// depot : adresse du dépôt affichée dans les pieds de page.
const depot = "https://github.com/gmoulard/NautiLink"

// construction : ce qui identifie le binaire en cours, pour les pieds de page
// et la supervision.
type construction struct {
	Numero, Build, Commit string
	Execution             string
}

func constructionServeur() construction {
	return construction{Numero: version, Build: build, Commit: commit, Execution: execution}
}

// CommitCourt : les 7 premiers caractères du commit, « local » sans commit.
func (c construction) CommitCourt() string {
	if c.Commit == "" {
		return "local"
	}
	if len(c.Commit) > 7 {
		return c.Commit[:7]
	}
	return c.Commit
}

// Depot : adresse du dépôt, pour les gabarits.
func (construction) Depot() string { return depot }

// Releases : page des Releases GitHub, lien de la version du pied de page
// (RG-WEB-24).
func (construction) Releases() string { return depot + "/releases" }

// Workflow : exécution du workflow qui a construit le serveur, lien du build
// du pied de page (RG-WEB-24) ; sans identifiant d'exécution, la liste des
// exécutions du workflow « webSite ».
func (c construction) Workflow() string {
	if c.Execution != "" {
		return depot + "/actions/runs/" + c.Execution
	}
	return depot + "/actions/workflows/webSite.yml"
}

// Site : site de présentation, lien du seul « NautiLink » du pied de page de
// l'Application web et du PDF, le premier : le site vitrine (D-149, D-178,
// D-215, RG-WEB-11) ; l'espace administrateur garde le dépôt (D-128).
func (construction) Site() string { return "https://nautilink.org" }

// Confidentialite : politique de confidentialité, section du site (D-195),
// lien du pied de page de chaque page de l'Application web.
func (construction) Confidentialite() string {
	return "https://nautilink.org/index.html#confidentialite"
}

// Memo : mémo sécurité en mer du site, lien du pied de page de chaque page
// de l'Application web (RG-SOS-22, D-166).
func (construction) Memo() string { return adresseMemo }

// AppStore : NautiLink sur l'App Store (D-259), lien du pied de page de
// chaque page de l'Application web et de la page de connexion.
func (construction) AppStore() string { return "https://apps.apple.com/app/nautilink/id6840381632" }

// String : « 0.0.1 (build 12, commit 93b0f97) ».
func (c construction) String() string {
	return fmt.Sprintf("%s (build %s, commit %s)", c.Numero, c.Build, c.CommitCourt())
}
