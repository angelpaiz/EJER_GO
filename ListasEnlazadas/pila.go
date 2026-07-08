import "fmt"

type pila struct {
	tope    *Nodo
	tamanio int
}

//push
func (pila *Pila) push(valor interface{}) {
	nuevoNodo := NuevoNodo(valor)
	pila.tope = nuevoNodo
	pila.tamanio++
}

//pop
func (pila *Pila) pop() (interface{}, error) {
	if pila.EstaVacia() {
		return nil, fmt.Errorf("la pil esta vacia")
	}
}
func (pila *Pila) EstaVacia() bool {
	return pila.tope == nil
}