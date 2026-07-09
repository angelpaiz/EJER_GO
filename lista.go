package main

import (
	
	"fmt"
);

type Listas struct{
	Cabeza *Nodo //Puntero al primer nodo
}

//INSERTAR INICIO 
func (Lis *Listas)InsertarInicio(valor int){
	nuevo := &Nodo{Valor: valor}
	nuevo.Siguiente = Lis.Cabeza
		Lis.Cabeza = nuevo;
}

//insertar al final
func (Lis *Listas)InsertarFinal(valor int){
	nuevo := &Nodo{Valor: valor}
	if Lis.Cabeza == nil{
		Lis.Cabeza = nuevo
		return
	}
	actualizar := Lis.Cabeza
	for actualizar.Siguiente != nil{
		actualizar = actualizar.Siguiente
	}
	actualizar.Siguiente = nuevo;
}

//imprimir lista
func(Lis *Listas) Imprimir(){
	ListaCompleta := Lis.Cabeza
	for ListaCompleta != nil{
		fmt.Printf("%d = ", ListaCompleta.Valor);
        ListaCompleta = ListaCompleta.Siguiente
	}
	fmt.Println("null");
}

//bUSCAR, Verificar, Analizar si un  valor existe en la lista
func(Lis *Listas) Buscar(valor int)bool{
	ListaCompleta := Lis.Cabeza;
	for ListaCompleta !=nil{
		

	}
	return false;
}