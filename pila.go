package main

import "fmt"

// Pila
type Pila struct {
	tope    *Nodo
	tamanio int
}

// Crear una pila nueva
func PilaNueva() *Pila {
	return &Pila{
		tope:    nil,
		tamanio: 0,
	}
}

// Verifica si la pila está vacía
func (pila *Pila) EstaVacia() bool {
	return pila.tope == nil
}

// Retorna el tamaño de la pila
func (pila *Pila) Tamanio() int {
	return pila.tamanio
}

// Retorna el elemento del tope sin eliminarlo
func (pila *Pila) Peek() (int, error) {
	if pila.EstaVacia() {
		return 0, fmt.Errorf("error: pila vacía")
	}
	return pila.tope.Valor, nil
}

// Insertar elemento en la pila
func (pila *Pila) Push(valor int) {
	nuevoNodo := NuevoNodo(valor)
	nuevoNodo.Siguiente = pila.tope
	pila.tope = nuevoNodo
	pila.tamanio++
}

// Eliminar elemento del tope
func (pila *Pila) Pop() (int, error) {
	if pila.EstaVacia() {
		return 0, fmt.Errorf("error: pila vacía")
	}

	valor := pila.tope.Valor
	pila.tope = pila.tope.Siguiente
	pila.tamanio--

	return valor, nil
}

// Imprimir la pila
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

// Vaciar la pila
func (pila *Pila) Vaciar() {
	pila.tope = nil
	pila.tamanio = 0
}

// Separar números pares e impares
func SepararParesImpares(p *Pila) (*Pila, *Pila) {
	pares := PilaNueva()
	impares := PilaNueva()

	for !p.EstaVacia() {
		numero, _ := p.Pop()

		if numero%2 == 0 {
			pares.Push(numero)
		} else {
			impares.Push(numero)
		}
	}

	return pares, impares
}

// Invertir la pila
func InvertirPila(p *Pila) *Pila {
	invertida := PilaNueva()

	for !p.EstaVacia() {
		valor, _ := p.Pop()
		invertida.Push(valor)
	}

	return invertida
}

// Contar números pares
func (pila *Pila) ContarPares() int {
	contador := 0
	actual := pila.tope

	for actual != nil {
		if actual.Valor%2 == 0 {
			contador++
		}
		actual = actual.Siguiente
	}

	return contador
}

// Sumar todos los elementos
func (pila *Pila) SumarElementos() int {
	suma := 0
	actual := pila.tope

	for actual != nil {
		suma += actual.Valor
		actual = actual.Siguiente
	}

	return suma
}

// Encontrar el valor máximo
func (pila *Pila) EncontrarMaximo() (int, error) {
	if pila.EstaVacia() {
		return 0, fmt.Errorf("error: la pila está vacía")
	}

	actual := pila.tope
	maximo := actual.Valor

	for actual != nil {
		if actual.Valor > maximo {
			maximo = actual.Valor
		}
		actual = actual.Siguiente
	}

	return maximo, nil
}

// Verificar si está ordenada de forma ascendente
func (pila *Pila) EstaOrdenadaAscendente() bool {
	actual := pila.tope

	for actual != nil && actual.Siguiente != nil {
		if actual.Valor < actual.Siguiente.Valor {
			return false
		}
		actual = actual.Siguiente
	}

	return true
}
