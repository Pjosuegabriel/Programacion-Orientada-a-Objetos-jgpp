package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"sistema-ebooks/biblioteca"
)

func imprimirFicha(recurso biblioteca.RecursoDigital) {
	fmt.Println(" ->", recurso.MostrarDetalle())
}

func verificarDisponibilidadAsync(libro *biblioteca.Librodigital, wg *sync.WaitGroup, logMu *sync.Mutex) {
	defer wg.Done()
	time.Sleep(100 * time.Millisecond)

	estado := "NO DISPONIBLE"
	if libro.EstaDisponible() {
		estado = "DISPONIBLE"
	}

	logMu.Lock()
	fmt.Printf("[Goroutine] Verificación de '%s' (%s): %s\n", libro.GetTitulo(), libro.ObtenerID(), estado)
	logMu.Unlock()
}

func main() {
	fmt.Println("=== BIBLIOTECA DIGITAL UIDE ===")

	var formatosSoportados [3]string = [3]string{"PDF", "EPUB", "iBA"}
	fmt.Println("\n1. Formatos soportados:", formatosSoportados)

	var catalogo []*biblioteca.Librodigital
	libro1 := biblioteca.NewLibrodigital("LIB01", "Fundamentos de POO en Go", "Hector Avalos", formatosSoportados[0])
	libro2 := biblioteca.NewLibrodigital("LIB02", "Arquitectura de Software", "Josué Pachay", formatosSoportados[1])
	libro3 := biblioteca.NewLibrodigital("LIB03", "Bases de Datos", "Arturo Pesantes", formatosSoportados[2])
	catalogo = append(catalogo, libro1, libro2, libro3)

	usuarios := make(map[string]*biblioteca.Usuario)
	usuarios["USU01"] = biblioteca.NewUsuario("USU01", "Josué Pachay", "Super Administrador")
	usuarios["USU02"] = biblioteca.NewUsuario("USU02", "Ing. Héctor Avalos", "Bibliotecario")
	usuarios["USU03"] = biblioteca.NewUsuario("USU03", "María Gómez", "Lector")

	fmt.Println("\n2. Listado Polimórfico:")
	for _, libro := range catalogo {
		imprimirFicha(libro)
	}
	for _, usr := range usuarios {
		imprimirFicha(usr)
	}

	fmt.Println("\n3. Verificación concurrente con Goroutines:")
	var wg sync.WaitGroup
	var logMu sync.Mutex
	for _, libro := range catalogo {
		wg.Add(1)
		go verificarDisponibilidadAsync(libro, &wg, &logMu)
	}
	wg.Wait()

	// Inicializar los 8 servicios web JSON
	servidor := biblioteca.NewServidorBiblioteca(catalogo, usuarios)
	mux := http.NewServeMux()
	servidor.RegistrarRutas(mux)

	fmt.Println("\n4. Servidor REST JSON activo en http://localhost:8080")
	fmt.Println("   Endpoints disponibles:")
	fmt.Println("   1) GET    http://localhost:8080/ebooks")
	fmt.Println("   2) GET    http://localhost:8080/ebooks/LIB01")
	fmt.Println("   3) POST   http://localhost:8080/ebooks")
	fmt.Println("   4) PUT    http://localhost:8080/ebooks/LIB01")
	fmt.Println("   5) DELETE http://localhost:8080/ebooks/LIB03")
	fmt.Println("   6) GET    http://localhost:8080/usuarios")
	fmt.Println("   7) POST   http://localhost:8080/usuarios")
	fmt.Println("   8) POST   http://localhost:8080/prestamos")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
