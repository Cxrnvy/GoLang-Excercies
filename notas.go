package main

import (
	"fmt"
)

func main() {
	var notas [6][4]float64
	var sumaClase float64

	for i := 5; i >= 0; i-- {
		fmt.Printf("Estudiante %d\n", i+1)
		for j := 3; j >= 0; j-- {
			fmt.Printf("Materia %d: ", j+1)
			fmt.Scanln(&notas[i][j])
		}
	}

	for i := 5; i >= 0; i-- {
		sliceNotas := notas[i][:]
		
		var sumaEstudiante float64 = 0
		maxNota := sliceNotas[0]
		minNota := sliceNotas[0]

		for j := len(sliceNotas) - 1; j >= 0; j-- {
			notaActual := sliceNotas[j]
			sumaEstudiante = sumaEstudiante + notaActual

			if notaActual > maxNota {
				maxNota = notaActual
			}
			
			if notaActual < minNota {
				minNota = notaActual
			}
		}

		promedioEstudiante := sumaEstudiante / 4.0
		sumaClase = sumaClase + sumaEstudiante

		fmt.Printf("Estudiante %d Promedio: %.2f Mayor: %.2f Menor: %.2f\n", i+1, promedioEstudiante, maxNota, minNota)
	}

	promedioGeneral := sumaClase / 24.0
	fmt.Printf("Promedio general: %.2f\n", promedioGeneral)
}
