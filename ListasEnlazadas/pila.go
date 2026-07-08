package main

import "fmt"

type Pila struct {
	tope    *Nodo
	tamanio int
}

func PilaNueva() *Pila {
	return &Pila{
		tope:    nil,
		tamanio: 0,
	}
}

// push
func (pila *Pila) push(valor int) {
	nuevoNodo := NuevoNodo(valor)
	nuevoNodo.Siguiente = pila.tope
	pila.tope = nuevoNodo
	pila.tamanio++
}

func NuevoNodo(valor int) *Nodo {
	return &Nodo{
		Valor:     valor,
		Siguiente: nil,
	}
}

// Pop elimina y retorna el elemento del tope de la pila
func (pila *Pila) Pop() (int, error) {
	if pila.EstaVacia() {
		return 0, fmt.Errorf("error: pila vacía")
	}
	valor := pila.tope.Valor
	pila.tope = pila.tope.Siguiente
	pila.tamanio--
	return valor, nil
}

func (pila *Pila) EstaVacia() bool {
	return pila.tope == nil
}

// Peek retorna el elemento del tope sin eliminarlo
func (pila *Pila) Peek() (int, error) {
	if pila.EstaVacia() {
		return 0, fmt.Errorf("error: pila vacía")
	}
	return pila.tope.Valor, nil
}

// EstaVacia verifica si la pila está vacía
func (pila *Pila) Si_EstaVacia() bool {
	return pila.tope == nil
}

// Tamaño retorna el número de elementos en la pila
func (pila *Pila) Tamanio() int {
	return pila.tamanio
}

// Imprimir muestra todos los elementos de la pila
func (pila *Pila) Imprimir() {
	if pila.EstaVacia() {
		fmt.Println("Pila vacía")
		return
	}
	actual := pila.tope
	fmt.Print("Tope -> ")
	for actual != nil {
		fmt.Printf("%d -> ", actual.Valor)
		actual = actual.Siguiente
	}
	fmt.Println("nil")
}

// Vaciar elimina todos los elementos de la pila
func (pila *Pila) Vaciar() {
	pila.tope = nil
	pila.tamanio = 0
}

// TAREAAAAAA
// ==========================
// EJERCICIO 1
// ==========================
func SepararParesImpares(p *Pila) (*Pila, *Pila) {
	pares := PilaNueva()
	impares := PilaNueva()
	aux := PilaNueva()

	for !p.EstaVacia() {
		valor, _ := p.Pop()
		aux.push(valor)

		if valor%2 == 0 {
			pares.push(valor)
		} else {
			impares.push(valor)
		}
	}

	for !aux.EstaVacia() {
		valor, _ := aux.Pop()
		p.push(valor)
	}

	return pares, impares
}

// ==========================
// EJERCICIO 2
// ==========================
func InvertirPila(p *Pila) *Pila {
	invertida := PilaNueva()

	for !p.EstaVacia() {
		valor, _ := p.Pop()
		invertida.push(valor)
	}

	return invertida
}
