package main

import (
	"fmt"
)

func maximo(numeros []int, c chan int) {
	max := numeros[0]
	for i := 1; i < len(numeros); i++ {
		if numeros[i] > max {
			max = numeros[i]
		}
	}
	c <- max
}

func producto(numeros []int, c chan int) {
	prod := 1
	for i := 0; i < len(numeros); i++ {
		prod = prod * numeros[i]
	}
	c <- prod
}

func pares(numeros []int, c chan int) {
	cont := 0
	for i := 0; i < len(numeros); i++ {
		if numeros[i]%2 == 0 {
			cont++
		}
	}
	c <- cont
}

func main() {
	var cantidad int
	fmt.Print("Cuantos numeros vas a ingresar: ")
	fmt.Scan(&cantidad)

	numeros := make([]int, cantidad)
	for i := 0; i < cantidad; i++ {
		fmt.Printf("Numero %d: ", i+1)
		fmt.Scan(&numeros[i])
	}

	cMax := make(chan int)
	cProd := make(chan int)
	cPares := make(chan int)

	go maximo(numeros, cMax)
	go producto(numeros, cProd)
	go pares(numeros, cPares)

	resMax := <-cMax
	resProd := <-cProd
	resPares := <-cPares

	fmt.Println("Maximo:", resMax)
	fmt.Println("Producto:", resProd)
	fmt.Println("Pares:", resPares)
}
