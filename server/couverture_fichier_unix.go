//go:build unix

package main

import (
	"os"
	"syscall"
)

// projeterFichier : contenu de [f] lu depuis le disque à la demande (mmap) ;
// le noyau garde en mémoire les pages utiles et les libère au besoin. Le
// fichier ne doit jamais être modifié sur place, seulement remplacé par
// renommage (outils/couverture-mensuel.sh).
func projeterFichier(f *os.File, taille int) ([]byte, error) {
	return syscall.Mmap(int(f.Fd()), 0, taille, syscall.PROT_READ, syscall.MAP_SHARED)
}

func libererFichier(b []byte) { _ = syscall.Munmap(b) }
