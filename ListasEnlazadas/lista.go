package main

import (
	"errors"
	"fmt"
)

type Listas struct {
	Cabeza *Nodo // Puntero al primer nodo
}

// INSERTAR INICIO
func (Lis *Listas) InsertarInicio(valor int) {
	nuevo := &Nodo{Valor: valor}
	nuevo.Siguiente = Lis.Cabeza
	Lis.Cabeza = nuevo
}

// INSERTAR AL FINAL
func (Lis *Listas) InsertarFinal(valor int) {
	nuevo := &Nodo{Valor: valor}

	if Lis.Cabeza == nil {
		Lis.Cabeza = nuevo
		return
	}

	actualizar := Lis.Cabeza
	for actualizar.Siguiente != nil {
		actualizar = actualizar.Siguiente
	}

	actualizar.Siguiente = nuevo
}

// IMPRIMIR LISTA
func (Lis *Listas) Imprimir() {
	ListaCompleta := Lis.Cabeza

	for ListaCompleta != nil {
		fmt.Printf("%d -> ", ListaCompleta.Valor)
		ListaCompleta = ListaCompleta.Siguiente
	}

	fmt.Println("null")
}

// BUSCAR
func (Lis *Listas) Buscar(valor int) bool {
	ListaCompleta := Lis.Cabeza

	for ListaCompleta != nil {
		if ListaCompleta.Valor == valor {
			return true
		}
		ListaCompleta = ListaCompleta.Siguiente
	}

	return false
}

// ELIMINAR
func (Lis *Listas) Eliminar(valor int) {
	if Lis.Cabeza == nil {
		return
	}

	if Lis.Cabeza.Valor == valor {
		Lis.Cabeza = Lis.Cabeza.Siguiente
		return
	}

	actual := Lis.Cabeza

	for actual.Siguiente != nil && actual.Siguiente.Valor != valor {
		actual = actual.Siguiente
	}

	if actual.Siguiente != nil {
		actual.Siguiente = actual.Siguiente.Siguiente
	}
}

// ENCONTRAR LA LONGITUD DE LA LISTA
func (Lis *Listas) Longitud() int {
	contador := 0
	actual := Lis.Cabeza

	for actual != nil {
		contador++
		actual = actual.Siguiente
	}

	return contador
}

// ENCONTRAR EL ÚLTIMO DATO
func (Lis *Listas) Ultimo() (int, error) {
	if Lis.Cabeza == nil {
		return 0, errors.New("Lista vacía")
	}

	actual := Lis.Cabeza

	for actual.Siguiente != nil {
		actual = actual.Siguiente
	}

	return actual.Valor, nil
}

// INSERTAR DESPUÉS DE UN VALOR
func (Lis *Listas) InsertarDespues(buscado, nuevo int) {
	actual := Lis.Cabeza

	for actual != nil {
		if actual.Valor == buscado {
			nuevoNodo := &Nodo{Valor: nuevo}
			nuevoNodo.Siguiente = actual.Siguiente
			actual.Siguiente = nuevoNodo
			return
		}

		actual = actual.Siguiente
	}
}

// INVERTIR LISTA
func (Lis *Listas) Invertir() {
	var prev, siguiente *Nodo
	actual := Lis.Cabeza

	for actual != nil {
		siguiente = actual.Siguiente
		actual.Siguiente = prev
		prev = actual
		actual = siguiente
	}

	Lis.Cabeza = prev
}

// ELIMINAR DUPLICADOS
func (Lis *Listas) EliminarDuplicados() {
	if Lis.Cabeza == nil {
		return
	}

	vistos := make(map[int]bool)
	vistos[Lis.Cabeza.Valor] = true

	actual := Lis.Cabeza

	for actual.Siguiente != nil {
		if vistos[actual.Siguiente.Valor] {
			actual.Siguiente = actual.Siguiente.Siguiente
		} else {
			vistos[actual.Siguiente.Valor] = true
			actual = actual.Siguiente
		}
	}
}
