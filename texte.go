package main

import "strings"

// corrigerTexte corrige tout le texte du fichier, ligne par ligne.
func corrigerTexte(texte string) string {
	// Les fichiers Windows finissent leurs lignes par "\r\n".
	// On les remplace par "\n" pour que la sortie utilise toujours "\n".
	texte = strings.ReplaceAll(texte, "\r\n", "\n")

	// On coupe le texte en lignes : chaque ligne est traitée séparément.
	lignes := strings.Split(texte, "\n")

	// On corrige chaque ligne, l'une après l'autre.
	for i := 0; i < len(lignes); i++ {
		lignes[i] = corrigerLigne(lignes[i])
	}

	// On recolle les lignes avec un retour à la ligne entre chacune.
	return strings.Join(lignes, "\n")
}

// corrigerLigne corrige une seule ligne de texte.
func corrigerLigne(ligne string) string {
	// strings.Fields coupe la ligne en mots et enlève les espaces en trop.
	mots := strings.Fields(ligne)

	// On recolle les mots avec une seule espace entre eux.
	return strings.Join(mots, " ")
}
