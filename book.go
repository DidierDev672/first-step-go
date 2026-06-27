package main

import (
	"fmt"
	"unicode/utf8" // Corregido: Importación limpia multilinea
)

// ==========================================
// SECCIÓN: CONFIGURACIÓN DE TIPOS Y ENUMS
// ==========================================

// EstadoLibro es nuestro tipo personalizado para el enumerado
type EstadoLibro int

// Implementación de Enumerador usando iota (0, 1, 2)
const (
	Pendiente EstadoLibro = iota // Vale 0
	Leido                        // Vale 1 (automático)
	Prestado                     // Vale 2 (automático)
)

// Método para que nuestro enumerador imprima texto amigable
func (e EstadoLibro) String() string {
	estados := [...]string{"📖 Pendiente", "✅ Leído", "🚚 Prestado"}
	if e < Pendiente || e > Prestado {
		return "❓ Desconocido"
	}
	return estados[e]
}

// Libro define la estructura unificada de la biblioteca
type Libro struct {
	ID     int
	Titulo string
	Autor  string
	Genero string
	Leido  bool
	Estado EstadoLibro
}

// Variables globales para las funciones del primer bloque académico
var misLibros []Libro
var proximoID = 1

// ==========================================
// SECCIÓN: FUNCIONES DEL CORE DE LA BIBLIOTECA
// ==========================================

func agregarLibro(titulo string, autor string, estado EstadoLibro) {
	nuevoLibro := Libro{
		ID:     proximoID,
		Titulo: titulo,
		Autor:  autor,
		Genero: "General",
		Leido:  estado == Leido, // Sincroniza con el enum
		Estado: estado,
	}
	misLibros = append(misLibros, nuevoLibro)
	proximoID++
	fmt.Printf("✓ Añadido: \"%s\"\n", titulo)
}

func listarLibros() {
	if len(misLibros) == 0 {
		fmt.Println("La librería está vacía.")
		return
	}

	fmt.Println("\n-- Mis Libros ---")
	for _, libro := range misLibros {
		fmt.Printf("[%d] %s - %s (%s)\n", libro.ID, libro.Titulo, libro.Autor, libro.Estado)
	}
	fmt.Println("-------------------------")
}

func marcarComoLeido(id int) {
	for i := range misLibros {
		if misLibros[i].ID == id {
			misLibros[i].Leido = true
			misLibros[i].Estado = Leido // Sincroniza también el estado optimizado
			fmt.Printf("🎉 ¡Felicidades! Terminaste de leer: %s\n", misLibros[i].Titulo)
			return
		}
	}
	fmt.Println("❌ Libro no encontrado.")
}

// ==========================================
// SECCIÓN: DEMOSTRACIONES ACADÉMICAS
// ==========================================

func evaluarIDLibro(id int) {
	if id%2 == 0 {
		fmt.Printf("El ID %d es PAR. Se almacena en el Servidor A.\n", id)
	} else {
		fmt.Printf("El ID %d es IMPAR. Se almacena en el Servidor B.\n", id)
	}
}

func demostracionBucles() {
	fmt.Println("Forma 1:")
	for i := 1; i <= 3; i++ {
		fmt.Printf("Reintentando conexión al mapa de datos... Intento %d\n", i)
	}

	fmt.Println("\nForma 2:")
	contador := 0
	for contador < 2 {
		fmt.Println(" Procesando lote de libros en segundo plano...")
		contador++
	}

	fmt.Println("\nForm 3:")
	peticionesProcesadas := 0
	for {
		peticionesProcesadas++
		if peticionesProcesadas == 2 {
			fmt.Println(" Servidor en espera simulado: Apagando de forma segura (break).")
			break
		}
	}
}

func obtenerPasilloBiblioteca(genero string) string {
	switch genero {
	case "Fantasia", "Ciencia Ficcion":
		return "Passillo A (Literatura Imaginativa)"
	case "Filosifia", "Sociologia":
		return "Pasillo B (Ciencias Humanas)"
	case "Terror":
		return "Pasillo C (Seccion Oscura)"
	default:
		return "Pasillo General"
	}
}

func demostracionArreglos() {
	var bibliotecaDestacados [2]Libro
	bibliotecaDestacados[0] = Libro{Titulo: "Fundacion", Autor: "Isaac Asimov", Genero: "Ciencia Ficcion"}
	bibliotecaDestacados[1] = Libro{Titulo: "La tregua", Autor: "Mario Benedetti", Genero: "Drama"}

	librosFantasicos := [...]Libro{
		{Titulo: "El Imperio Final", Autor: "Brandon Sanderson", Genero: "Fantasia"},
		{Titulo: "El Hobbit", Autor: "J.R.R Tolkien", Genero: "Fantasia"},
	}

	fmt.Printf("Arreglo Fijo (Capacidad %d): %v\n", len(bibliotecaDestacados), bibliotecaDestacados)
	fmt.Printf("Arreglo Inferido (Capacidad %d): %v\n", len(librosFantasicos), librosFantasicos)
}

func gestionSlices() []Libro {
	var bibliotecaDinamica []Libro

	libro1 := Libro{Titulo: "Líquid Modernity", Autor: "Zygmunt Bauman", Genero: "Sociología"}
	bibliotecaDinamica = append(bibliotecaDinamica, libro1)

	bibliotecaDinamica = append(bibliotecaDinamica,
		Libro{Titulo: "El imperativo de la responsabilidad", Autor: "Hans Jonas", Genero: "Filosofía"},
		Libro{Titulo: "Sobre la fotografía", Autor: "Susan Sontag", Genero: "Ensayos"},
	)

	fmt.Println("\n--- Catálogo de Slices Dinámicos ---")
	for indice, libro := range bibliotecaDinamica {
		fmt.Printf("%d. %s escrito por %s\n", indice+1, libro.Titulo, libro.Autor)
	}

	return bibliotecaDinamica
}

func gestionMapas(libros []Libro) {
	indiceLibros := make(map[string]Libro)
	for _, l := range libros {
		indiceLibros[l.Titulo] = l
	}

	tituloBuscar := "Fundacion"
	libro, existe := indiceLibros[tituloBuscar]

	fmt.Println("\n--- Búsqueda en Mapa ---")
	if existe {
		fmt.Printf("¡Encontrado! El autor de '%s' es %s.\n", tituloBuscar, libro.Autor)
	} else {
		fmt.Println("El libro no se encuentra indexado.")
	}
}

func registrarLibrosEnLote(librosNuevos ...Libro) ([]Libro, int) {
	var loteProcesado []Libro
	for _, libro := range librosNuevos {
		if libro.Titulo != "" {
			loteProcesado = append(loteProcesado, libro)
		}
	}
	return loteProcesado, len(loteProcesado)
}

// ==========================================
// SECCIÓN: OPTIMIZACIÓN AVANZADA Y OPTIMIZADORES
// ==========================================

func agregarLibroOptimizando(lista *[]Libro, proximoID *int, titulo string, autor string, estado EstadoLibro) {
	nuevoLibro := Libro{
		ID:     *proximoID,
		Titulo: titulo,
		Autor:  autor,
		Genero: "General",
		Estado: estado,
	}
	*lista = append(*lista, nuevoLibro)
	*proximoID++
	fmt.Printf("✓ Sistema Backend: Memoria optimizada al añadir \"%s\"\n", titulo)
}

func actualizarEstado(libro *Libro, nuevoEstado EstadoLibro) {
	libro.Estado = nuevoEstado
	fmt.Printf("⚡ Estado actualizado en memoria para: %s -> %s\n", libro.Titulo, libro.Estado)
}

func analizarMetadatosLibro(titulo string) {
	bytesContados := len(titulo)
	runasContadas := utf8.RuneCountInString(titulo)

	fmt.Printf("\n[Analizando Título: \"%s\"]\n", titulo)
	fmt.Printf("  • Tamaño en Bytes (Memoria cruda): %d bytes\n", bytesContados)
	fmt.Printf("  • Tamaño en Runas (Caracteres reales): %d caracteres\n", runasContadas)

	if bytesContados != runasContadas {
		fmt.Println("  ⚠️ Alerta de Rendimiento: Este título contiene caracteres UTF-8 multi-byte.")
	}
}

// ==========================================
// FUNCIÓN PRINCIPAL (ORQUESTADOR)
// ==========================================

func main() {
	fmt.Println("=== SISTEMA DE ALTA EFICIENCIA PARA BIBLIOTECAS ===\n")

	// Inicializamos nuestras variables locales para el entorno optimizado
	misLibrosPunteros := make([]Libro, 0)
	idControlador := 1

	// 1. Añadimos libros pasando la DIRECCIÓN DE MEMORIA (&)
	agregarLibroOptimizando(&misLibrosPunteros, &idControlador, "Fundación", "Isaac Asimov", Pendiente)
	agregarLibroOptimizando(&misLibrosPunteros, &idControlador, "El Imperio Final", "Brandon Sanderson", Leido)

	// 2. Demostración de Runas vs Bytes
	analizarMetadatosLibro(misLibrosPunteros[0].Titulo)
	analizarMetadatosLibro(misLibrosPunteros[1].Titulo)

	// 3. Modificación directa con Punteros
	fmt.Println("\n--- Simulación de Préstamo ---")
	actualizarEstado(&misLibrosPunteros[0], Prestado)

	// 4. Verificación del Catálogo Completo
	fmt.Println("\n--- Catálogo Final de la Biblioteca ---")
	for _, libro := range misLibrosPunteros {
		fmt.Printf("[%d] %s - %s (%s)\n", libro.ID, libro.Titulo, libro.Autor, libro.Estado)
	}
}