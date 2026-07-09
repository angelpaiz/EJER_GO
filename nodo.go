package main

type Nodo struct {
	Valor     int
	Siguiente *Nodo
}

func NuevoNodo(valor int) *Nodo {
	return &Nodo{
		Valor: valor,
	}
}
