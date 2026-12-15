package main

import (
	"strconv"
	"strings"
)

// corrigerMarqueurs applique les marqueurs d'une ligne.
// Pour l'instant, seulement (hex).
func corrigerMarqueurs(ligne string) string {
	// On coupe la ligne en mots.
	mots := strings.Fields(ligne)

	// On regarde les mots un par un : i est le numéro du mot.
	for i, mot := range mots {
		if mot == "(hex)" {
			// On change le mot d'avant, seulement s'il existe (sinon le programme planterait).
			if i > 0 {
				// On lit le mot d'avant comme un nombre hexadécimal (base 16).
				nombre, err := strconv.ParseInt(mots[i-1], 16, 64)
				// Si c'est bien un nombre, on le remplace par sa valeur en décimal (base 10).
				if err == nil {
					mots[i-1] = strconv.FormatInt(nombre, 10)
				}
			}
			// On efface le marqueur.
			mots[i] = ""
		}
	}

	// On recolle les mots, puis on enlève les espaces en trop laissés par les marqueurs effacés.
	ligne = strings.Join(mots, " ")
	return strings.Join(strings.Fields(ligne), " ")
}
