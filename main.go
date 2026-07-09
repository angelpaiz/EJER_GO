package main

import "fmt"

func main() {

	//--------Ejercicio 1--------
	pila1 := PilaNueva()
	pila1.Push(8)
	pila1.Push(15)
	pila1.Push(22)
	pila1.Push(9)
	pila1.Push(14)

	fmt.Println("EJERCICIO NO.1")
	fmt.Print("Pila: ")
	pila1.Imprimir()
	fmt.Println("Cantidad de pares:", pila1.ContarPares())

	//--------Ejercicio 2--------
	pila2 := PilaNueva()
	pila2.Push(5)
	pila2.Push(12)
	pila2.Push(18)
	pila2.Push(25)

	fmt.Println("\nEJERCICIO NO.2")
	fmt.Print("Pila: ")
	pila2.Imprimir()
	fmt.Println("Suma de elementos:", pila2.SumarElementos())

	//--------Ejercicio 3--------
	pila3 := PilaNueva()
	pila3.Push(60)
	pila3.Push(35)
	pila3.Push(90)
	pila3.Push(12)
	pila3.Push(48)

	fmt.Println("\nEJERCICIO NO.3")
	fmt.Print("Pila: ")
	pila3.Imprimir()

	maximo, err := pila3.EncontrarMaximo()
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Máximo:", maximo)
	}

	//--------Ejercicio 4--------
	pila4 := PilaNueva()
	pila4.Push(2)
	pila4.Push(4)
	pila4.Push(6)
	pila4.Push(8)

	fmt.Println("\nEJERCICIO NO.4")
	fmt.Print("Pila: ")
	pila4.Imprimir()
	fmt.Println("¿Está ordenada ascendentemente?:", pila4.EstaOrdenadaAscendente())
}
