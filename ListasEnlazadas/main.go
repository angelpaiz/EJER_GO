package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {

	pila := Pila{}

	fmt.Print("Creacion de una pila\n")
	pila.Imprimir()

	fmt.Println("agregar datos (PUSH)")
	pila.push(19)
	pila.push(34)
	pila.push(43)
	pila.push(53)
	pila.push(32)
	pila.push(55)
	pila.push(76)
	pila.push(18)
	pila.push(13)
	pila.push(15)
	pila.push(16)
	pila.push(88)
	pila.push(11)
	pila.push(12)
	pila.push(37)
	pila.push(111)
	pila.push(10)
	pila.Imprimir()

	fmt.Println("Tamaño de la Pila")
	tamanio := pila.Tamanio()
	fmt.Println("Tamaño:", tamanio)

	// ==========================
	// TAREA 1
	// ==========================
	fmt.Println("\n===== EJERCICIO 1 =====")

	pares, impares := SepararParesImpares(&pila)

	fmt.Println("Pila de pares:")
	pares.Imprimir()

	fmt.Println("Pila de impares:")
	impares.Imprimir()

	// ==========================
	// TAREA 2
	// ==========================
	fmt.Println("\n===== EJERCICIO 2 =====")

	pilaInvertir := Pila{}

	pilaInvertir.push(1)
	pilaInvertir.push(2)
	pilaInvertir.push(3)
	pilaInvertir.push(4)
	pilaInvertir.push(5)

	fmt.Println("Pila original:")
	pilaInvertir.Imprimir()

	invertida := InvertirPila(&pilaInvertir)

	fmt.Println("Pila invertida:")
	invertida.Imprimir()

	// ==========================
	// TAREA 3
	// ==========================
	fmt.Println("\n===== EJERCICIO 3 =====")

	rand.Seed(time.Now().UnixNano())

	vector := make([]int, 10)

	for i := 0; i < len(vector); i++ {
		vector[i] = rand.Intn(100)
	}

	fmt.Println("Datos aleatorios:")

	for i := 0; i < len(vector); i++ {
		fmt.Print(vector[i], " ")
	}

	fmt.Println("\nTamaño del vector:", len(vector))

}
