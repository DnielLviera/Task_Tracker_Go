package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Comando interface para todos los comandos
type Comando interface {
	Ejecutar(args []string)
	Nombre() string
	Descripcion() string
}

// ComandoAgregar agrega nuevas tareas
type ComandoAgregar struct {
	gestor *GestorTareas
}

func (c *ComandoAgregar) Ejecutar(args []string) {
	if len(args) == 0 {
		fmt.Println("Uso: agregar \"descripción completa con espacios\" [categoría]")
		fmt.Println("Ejemplos:")
		fmt.Println("  agregar \"Estudiar capítulo 5 del libro\" Universidad")
		fmt.Println("  agregar \"Comprar leche, pan y huevos\" Casa")
		fmt.Println("  agregar \"Reunión con el equipo a las 3 PM\" Trabajo")
		return
	}

	// Procesar argumentos considerando comillas
	descripcion, categoria := c.procesarArgumentos(args)

	if descripcion == "" {
		fmt.Println("Error: La descripción no puede estar vacía")
		return
	}

	id := c.gestor.AgregarTarea(descripcion, categoria)
	fmt.Printf("Tarea agregada con ID %d\n", id)
	fmt.Printf("Descripción: %s\n", descripcion)
	fmt.Printf("Categoría: %s\n", categoria)
}

func (c *ComandoAgregar) procesarArgumentos(args []string) (string, string) {
	input := strings.Join(args, " ")

	// Si no hay comillas, usar todo como descripción
	if !strings.Contains(input, "\"") {
		return input, "General"
	}

	// Extraer texto entre comillas
	start := strings.Index(input, "\"")
	end := strings.LastIndex(input, "\"")

	if start == end {
		// Solo una comilla, usar desde ahí hasta el final
		descripcion := input[start+1:]
		return strings.TrimSpace(descripcion), "General"
	}

	descripcion := input[start+1 : end]
	resto := strings.TrimSpace(input[end+1:])

	categoria := "General"
	if resto != "" {
		categoria = strings.Fields(resto)[0]
	}

	return strings.TrimSpace(descripcion), categoria
}

func (c *ComandoAgregar) Nombre() string { return "agregar" }
func (c *ComandoAgregar) Descripcion() string {
	return "Agrega una nueva tarea: agregar \"descripción\" [categoría]"
}

// ComandoListar lista todas las tareas
type ComandoListar struct {
	gestor *GestorTareas
}

func (c *ComandoListar) Ejecutar(args []string) {
	filtro := "todas"
	if len(args) > 0 {
		filtro = args[0]
	}

	var tareas []*Tarea

	switch strings.ToLower(filtro) {
	case "todas":
		tareas = c.gestor.ListarTareas()
		fmt.Println("\n--- TODAS LAS TAREAS ---")
	case "pendientes":
		tareas = c.gestor.ListarTareasPorEstado(Pendiente)
		fmt.Println("\n--- TAREAS PENDIENTES ---")
	case "completadas":
		tareas = c.gestor.ListarTareasPorEstado(Completada)
		fmt.Println("\n--- TAREAS COMPLETADAS ---")
	case "canceladas":
		tareas = c.gestor.ListarTareasPorEstado(Cancelada)
		fmt.Println("\n--- TAREAS CANCELADAS ---")
	default:
		tareas = c.gestor.ListarTareasPorCategoria(filtro)
		fmt.Printf("\n--- TAREAS EN CATEGORÍA: %s ---\n", filtro)
	}

	if len(tareas) == 0 {
		fmt.Println("No hay tareas para mostrar")
		return
	}

	for _, tarea := range tareas {
		fmt.Printf("%d. %s [%s] - %s\n",
			tarea.ID,
			tarea.Descripcion,
			tarea.Estado.String(),
			tarea.Categoria)
	}
}

func (c *ComandoListar) Nombre() string { return "listar" }
func (c *ComandoListar) Descripcion() string {
	return "Lista tareas: listar [todas|pendientes|completadas|canceladas|categoría]"
}

// ComandoCompletar marca tareas como completadas
type ComandoCompletar struct {
	gestor *GestorTareas
}

func (c *ComandoCompletar) Ejecutar(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: completar <id>")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("ID debe ser un número")
		return
	}

	tarea, err := c.gestor.ObtenerTarea(id)
	if err != nil {
		fmt.Println(err)
		return
	}

	tarea.MarcarCompletada()
	c.gestor.GuardarEnArchivo()
	fmt.Printf("Tarea %d marcada como completada\n", id)
}

func (c *ComandoCompletar) Nombre() string { return "completar" }
func (c *ComandoCompletar) Descripcion() string {
	return "Marca una tarea como completada: completar <id>"
}

// ComandoCancelar marca tareas como canceladas
type ComandoCancelar struct {
	gestor *GestorTareas
}

func (c *ComandoCancelar) Ejecutar(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: cancelar <id>")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("ID debe ser un número")
		return
	}

	tarea, err := c.gestor.ObtenerTarea(id)
	if err != nil {
		fmt.Println(err)
		return
	}

	tarea.MarcarCancelada()
	c.gestor.GuardarEnArchivo()
	fmt.Printf("Tarea %d marcada como cancelada\n", id)
}

func (c *ComandoCancelar) Nombre() string { return "cancelar" }
func (c *ComandoCancelar) Descripcion() string {
	return "Marca una tarea como cancelada: cancelar <id>"
}

// ComandoEliminar elimina tareas
type ComandoEliminar struct {
	gestor *GestorTareas
}

func (c *ComandoEliminar) Ejecutar(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: eliminar <id>")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("ID debe ser un número")
		return
	}

	if err := c.gestor.EliminarTarea(id); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("Tarea %d eliminada\n", id)
}

func (c *ComandoEliminar) Nombre() string { return "eliminar" }
func (c *ComandoEliminar) Descripcion() string {
	return "Elimina una tarea: eliminar <id>"
}

// ComandoCategorias muestra las categorías
type ComandoCategorias struct {
	gestor *GestorTareas
}

func (c *ComandoCategorias) Ejecutar(args []string) {
	categorias := c.gestor.ObtenerCategorias()
	fmt.Println("\n--- CATEGORÍAS ---")
	for i, categoria := range categorias {
		fmt.Printf("%d. %s\n", i+1, categoria)
	}
}

func (c *ComandoCategorias) Nombre() string { return "categorias" }
func (c *ComandoCategorias) Descripcion() string {
	return "Muestra todas las categorías"
}

// ComandoAyuda muestra la ayuda
type ComandoAyuda struct {
	comandos map[string]Comando
}

func (c *ComandoAyuda) Ejecutar(args []string) {
	fmt.Println("\n--- AYUDA - COMANDOS DISPONIBLES ---")
	for _, comando := range c.comandos {
		fmt.Printf("- %s: %s\n", comando.Nombre(), comando.Descripcion())
	}
	fmt.Println("- salir: Sale del programa")
}

func (c *ComandoAyuda) Nombre() string { return "ayuda" }
func (c *ComandoAyuda) Descripcion() string {
	return "Muestra esta ayuda"
}

// ManejadorComandos gestiona todos los comandos
type ManejadorComandos struct {
	comandos map[string]Comando
}

func NewManejadorComandos(gestor *GestorTareas) *ManejadorComandos {
	manejador := &ManejadorComandos{
		comandos: make(map[string]Comando),
	}

	// Registrar comandos
	manejador.comandos["agregar"] = &ComandoAgregar{gestor: gestor}
	manejador.comandos["listar"] = &ComandoListar{gestor: gestor}
	manejador.comandos["completar"] = &ComandoCompletar{gestor: gestor}
	manejador.comandos["cancelar"] = &ComandoCancelar{gestor: gestor}
	manejador.comandos["eliminar"] = &ComandoEliminar{gestor: gestor}
	manejador.comandos["categorias"] = &ComandoCategorias{gestor: gestor}
	manejador.comandos["ayuda"] = &ComandoAyuda{comandos: manejador.comandos}

	return manejador
}

func (m *ManejadorComandos) EjecutarComando(entrada string) bool {
	partes := strings.Fields(entrada)
	if len(partes) == 0 {
		return true
	}

	comandoStr := partes[0]
	args := partes[1:]

	if comandoStr == "salir" {
		return false
	}

	comando, existe := m.comandos[comandoStr]
	if !existe {
		fmt.Printf("Comando desconocido: %s. Usa 'ayuda' para ver comandos disponibles.\n", comandoStr)
		return true
	}

	comando.Ejecutar(args)
	return true
}
