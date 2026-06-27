package main

import (
	"fmt"
	"time"
)

// Nuestro modelo de datos
type Autor struct {
	ID     int
	Nombre string
	Tipo   string // "Libro", "Comic", "Manga"
}

// 1. Erroes personalizados

// ErrAutorInvalido guarda el contexto de por qué falló el registro
type ErrAutorInvalido struct {
	AutorID int
	Razon   string
}

// Para que sea un error oficial en Go, debe tener el metodo Error() string
func (e *ErrAutorInvalido) Error() string {
	return fmt.Sprintf("❌ Error con Autor ID %d: %s", e.AutorID, e.Razon)
}

// WORKERS (Trabajadores en Segundo plano)

// El worker recibe tareas del canal 'autoresIn' y envía resultados al canal 'resultadosOut'
func workerProcesador(idWorker int, autoresIn <-chan Autor, resultadosOut chan<- string) {
	for autor := range autoresIn {
		fmt.Printf("[Worker %d] Iniciando procesamiento de: %s (%s)\n", idWorker, autor.Nombre, autor.Tipo)

		// Simulamos que guardar en la base de datos toma 1 segundo
		time.Sleep(1 * time.Second)

		// Validacion usando nuestro error personalizado
		if autor.Nombre == "" {
			errPersonalizado := &ErrAutorInvalido{AutorID: autor.ID, Razon: "El nombre no puede estar vacío"}
			resultadosOut <- errPersonalizado.Error()
			continue
		}

		resultadosOut <- fmt.Sprintf("✓ [Worker %d] Autor '%s' registrado con éxito.", idWorker, autor.Nombre)
	}
}

// 3 y 4. Select y Timeouts
func procesarConControl(canalResultado chan string) {
	// Usamos un SELECT para escuchar qué pasa primero: o termina el trabajo, o se acaba el tiempo
	select {
	case mensaje := <-canalResultado:
		fmt.Println(mensaje)
	case <-time.After(500 * time.Millisecond): // 4. Timeout: Si tarda más de 500ms, aborta
		fmt.Println("⏳ Timeout: El servidor tardó demasiado en procesar este autor.")
	}
}

func main() {
	fmt.Println("=== SISTEMA DE REGISTRO CONCURRENTE DE AUTORES ===\n")

	// Lista de autores a procesar
	listaAutores := []Autor{
		{ID: 1, Nombre: "Brandon Sanderson", Tipo: "Libro"},
		{ID: 2, Nombre: "Alan Moore", Tipo: "Cómic"},
		{ID: 3, Nombre: "", Tipo: "Manga"}, // Esto provocará nuestro error personalizado
		{ID: 4, Nombre: "Eiichiro Oda", Tipo: "Manga"},
	}

	// 2. Creacion de Canales (Channels)
	canalTareas := make(chan Autor, len(listaAutores))
	canalResultados := make(chan string, len(listaAutores))

	// 5. Lanzamos nuestro Worker Pool (2 trabajadores en segundo plano)
	// Ponemos la palabra 'go' para que corran de forma concurrente (Goroutines)

	for w := 1; w <= 2; w++ {
		go workerProcesador(w, canalTareas, canalResultados)
	}

	// Enviamos los autores al canal de tareas
	for _, autor := range listaAutores {
		canalTareas <- autor
	}

	close(canalTareas) // Cerramos el canal de tareas para avisar a los workers que ya no hay más trabajo
	// Recogemos y mostramos los resultados usando nuestra función con Select e If/Else
	fmt.Println("--- Iniciando Procesamiento masivo ---")
	for i := 0; i < len(listaAutores); i++ {
		procesarConControl(canalResultados)
	}

	fmt.Println("\n=== Procesamiento finalizado ===")
}
