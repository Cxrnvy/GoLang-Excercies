package main

import (
	"fmt"
)
// estrucura map[tipodeclave]tipovalor
func main() {
	votos := map[string]int{
		"deportes":    0,
		"videojuegos": 0,
		"cine":        0,
		"musica":      0,
	}

	votosRestantes := 5
	for votosRestantes > 0 {
		var voto string
		fmt.Printf("Voto %d: ", votosRestantes)
		fmt.Scanln(&voto)

		if _, existe := votos[voto]; existe {
			votos[voto] = votos[voto] + 1
			votosRestantes--
		} else {
			fmt.Println("Opcion incorrecta")
		}
	}

	for actividad, cantidad := range votos {
		fmt.Printf("%s: %d\n", actividad, cantidad)
	}

	var maxVotos int = -1
	var actividadGanadora string = ""

	for actividad, cantidad := range votos {
		if cantidad > maxVotos {
			maxVotos = cantidad
			actividadGanadora = actividad
		}
	}

	fmt.Printf("Ganador: %s con %d\n", actividadGanadora, maxVotos)
}
