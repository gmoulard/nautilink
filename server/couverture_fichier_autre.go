//go:build !unix

package main

import (
	"io"
	"os"
)

// projeterFichier : sans mmap (poste Windows), fichier lu en mémoire.
func projeterFichier(f *os.File, taille int) ([]byte, error) {
	b := make([]byte, taille)
	_, err := io.ReadFull(io.NewSectionReader(f, 0, int64(taille)), b)
	return b, err
}

func libererFichier([]byte) {}
