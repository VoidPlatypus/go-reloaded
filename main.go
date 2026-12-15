package main

import (
	"fmt"
	"os"
)

// main est le point de départ du programme.
// On le lance avec : go run . sample.txt result.txt
func main() {
	// os.Args contient les mots tapés dans le terminal.
	// Case 0 : le programme, case 1 : le fichier d'entrée, case 2 : le fichier de sortie.
	// Il faut donc exactement 3 cases.
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: go run . <input> <output>")
		os.Exit(1) // on arrête le programme avec le code 1 : "il y a un problème"
	}

	fichierEntree := os.Args[1]
	fichierSortie := os.Args[2]

	// On refuse d'écrire dans le fichier d'entrée : il ne doit jamais être modifié.
	if fichierEntree == fichierSortie {
		fmt.Fprintln(os.Stderr, "Error: le fichier d'entrée et le fichier de sortie doivent être différents")
		os.Exit(1)
	}

	// On lit tout le fichier d'entrée.
	donnees, err := os.ReadFile(fichierEntree)
	if err != nil { // err n'est pas vide : la lecture a échoué (fichier absent, par exemple)
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	// On corrige le texte (string(donnees) transforme les octets en texte).
	resultat := corrigerTexte(string(donnees))

	// On écrit le texte corrigé dans le fichier de sortie.
	err = os.WriteFile(fichierSortie, []byte(resultat), 0644)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
