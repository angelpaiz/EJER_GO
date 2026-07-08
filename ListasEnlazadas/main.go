package main

import "fmt"

func main() {
	lista := Listas{}

	lista.InsertarFinal(10)
	lista.InsertarFinal(20)
	lista.InsertarFinal(5)

	fmt.Println("Lista original:")
	lista.Imprimir()

	fmt.Println("Buscar un dato:", lista.Buscar(20))

	lista.Eliminar(5)

	fmt.Println("Lista después de eliminar 5:")
	lista.Imprimir()

	fmt.Println("Longitud de la lista:", lista.Longitud())

	ultimo, err := lista.Ultimo()
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Último valor:", ultimo)
	}

	lista.InsertarDespues(10, 15)

	fmt.Println("Lista después de insertar 15 después del penúltimo dato:")
	lista.Imprimir()

	// Agregar más datos para probar las nuevas funciones
	lista.InsertarFinal(20)
	lista.InsertarFinal(20)
	lista.InsertarFinal(30)
	lista.InsertarFinal(30)

	fmt.Println("\nLista antes de invertir:")
	lista.Imprimir()

	lista.Invertir()
	fmt.Println("Lista invertida:")
	lista.Imprimir()

	lista.Invertir()

	fmt.Println("\nLista antes de eliminar duplicados:")
	lista.Imprimir()

	lista.EliminarDuplicados()
	fmt.Println("Lista después de eliminar duplicados:")
	lista.Imprimir()

}
