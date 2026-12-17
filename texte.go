package main

import (
	"strconv"
	"strings"
)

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

func corrigerLigne(ligne string) string {

	ligne = corrigerMarqueursHex(ligne)
	ligne = corrigerMarqueursBin(ligne)
	ligne = corrigerMarqueursUp(ligne)
	ligne = corrigerMarqueursLow(ligne)
	ligne = corrigerMarqueursCap(ligne)
	ligne = corrigerMarqueursAvecNombre(ligne)

	return ligne
}

// corrigerMarqueursHex applique les marqueurs d'une ligne.
func corrigerMarqueursHex(ligne string) string {
	mots := strings.Fields(ligne)

	for i, mot := range mots {
		if mot == "(hex)" {
			if i > 0 {
				nombre, err := strconv.ParseInt(mots[i-1], 16, 64)
				if err == nil {
					mots[i-1] = strconv.FormatInt(nombre, 10)
				}
			}
			mots[i] = ""
		}
	}

	ligne = strings.Join(mots, " ")
	return strings.Join(strings.Fields(ligne), " ")
}

func corrigerMarqueursBin(ligne string) string {
	mots := strings.Fields(ligne)

	for i, mot := range mots {
		if mot == "(bin)" {
			if i > 0 {
				nombre, err := strconv.ParseInt(mots[i-1], 2, 64)
				if err == nil {
					mots[i-1] = strconv.FormatInt(nombre, 10)
				}
			}
			mots[i] = ""
		}
	}

	ligne = strings.Join(mots, " ")
	return strings.Join(strings.Fields(ligne), " ")
}

func corrigerMarqueursUp(ligne string) string {
	mots := strings.Fields(ligne)

	for i, mot := range mots {
		if mot == "(up)" {
			if i > 0 {
				mots[i-1] = strings.ToUpper(mots[i-1])
			}
			mots[i] = ""
		}
	}

	ligne = strings.Join(mots, " ")
	return strings.Join(strings.Fields(ligne), " ")
}

func corrigerMarqueursLow(ligne string) string {
	mots := strings.Fields(ligne)

	for i, mot := range mots {
		if mot == "(low)" {
			if i > 0 {
				mots[i-1] = strings.ToLower(mots[i-1])
			}
			mots[i] = ""
		}
	}

	ligne = strings.Join(mots, " ")
	return strings.Join(strings.Fields(ligne), " ")
}

func corrigerMarqueursCap(ligne string) string {
	mots := strings.Fields(ligne)

	for i, mot := range mots {
		if mot == "(cap)" {
			if i > 0 && mots[i-1] != "" {
				mots[i-1] = strings.ToUpper(mots[i-1][:1]) + strings.ToLower(mots[i-1][1:])
			}
			mots[i] = ""
		}
	}

	ligne = strings.Join(mots, " ")
	return strings.Join(strings.Fields(ligne), " ")
}

func corrigerMarqueursAvecNombre(ligne string) string {
	mots := strings.Fields(ligne)
	for i, mot := range mots {
		if (mot == "(up," || mot == "(low," || mot == "(cap,") && i+1 < len(mots) {
			nombre, err := strconv.Atoi(strings.TrimSuffix(mots[i+1], ")"))
			if err == nil {
				for j := i - 1; j >= 0 && nombre > 0; j-- {
					if strings.Trim(mots[j], ".,!?:;'") != "" {
						mots[j] = changerMot(mots[j], mot)
						nombre--
					}
				}
				mots[i] = ""
				mots[i+1] = ""
			}
		}
	}
	return strings.Join(strings.Fields(strings.Join(mots, " ")), " ")
}
func changerMot(mot string, marqueur string) string {
	if marqueur == "(up," {
		return strings.ToUpper(mot)
	}
	if marqueur == "(low," {
		return strings.ToLower(mot)
	}
	return strings.ToUpper(mot[:1]) + strings.ToLower(mot[1:])
}
