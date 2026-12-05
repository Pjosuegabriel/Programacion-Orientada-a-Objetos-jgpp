package main

import (
	"fmt"
	"sistema-ebooks/biblioteca"
)

func imprimirFicha(recurso biblioteca.RecursoDigital) {
	fmt.Println(" ->", recurso.MostrarDetalle())
}

func main() {
	fmt.Println("=== SISTEMA DE GESTIÓN DE LIBROS ELECTRÓNICOS (VS CODE) ===")

	// Array de tamaño fijo para formatos de libros digitales
	var formatosSoportados [3]string = [3]string{"PDF", "EPUB", "iBA"}
	fmt.Println("\n1. Formatos soportados:", formatosSoportados)

	// Slice dinámico para el catálogo
	var catalogo []*biblioteca.Librodigital

	libro1 := biblioteca.NewLibrodigital("LIB01", "Fundamentos de POO en Go", "Hector Avalos", formatosSoportados[0])
	libro2 := biblioteca.NewLibrodigital("LIB02", "Arquitectura de Software", "Josué Pachay", formatosSoportados[1])
	libro3 := biblioteca.NewLibrodigital("LIB03", "Bases de Datos", "Arturo Pesantes", formatosSoportados[2])

	catalogo = append(catalogo, libro1, libro2, libro3)

	// Map para buscar usuarios por su ID.
	usuarios := make(map[string]*biblioteca.Usuario)
	usuarios["USU01"] = biblioteca.NewUsuario("USU01", "Josué Pachay", "Super Administrador")
	usuarios["USU02"] = biblioteca.NewUsuario("USU02", "Ing. Héctor Avalos", "Bibliotecario")
	usuarios["USU03"] = biblioteca.NewUsuario("USU03", "María Gómez", "Lector")

	// Polimorfismo usando la interfaz RecursoDigital.
	fmt.Println("\n2. Listado Polimórfico:")
	for _, libro := range catalogo {
		imprimirFicha(libro)
	}
	for _, usr := range usuarios {
		imprimirFicha(usr)
	}

	// Autenticación JWT y actualización encapsulada del estado del libro.
	fmt.Println("\n3. Autenticación con JWT y Préstamo de Libro:")
	lector := usuarios["USR03"]
	token, err := lector.GenerarTokenSesion()
	if err != nil {
		fmt.Println("Error al generar token:", err)
	} else {
		fmt.Printf("Sesión iniciada para %s (%s)\n", lector.GetNombre(), lector.GetRol())
		fmt.Printf("Token JWT generado: %s...\n", token[:35])
	}

	if libro1.EstaDisponible() {
		libro1.CambiarDisponibilidad(false)
		fmt.Printf("\nEl libro '%s' ha sido prestado con éxito.\n", libro1.GetTitulo())
	}

	fmt.Println("\nEstado actualizado del libro:")
	imprimirFicha(libro1)
}
