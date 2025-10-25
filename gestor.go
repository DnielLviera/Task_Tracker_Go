package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"
)

// GestorTareas maneja la colección de tareas
type GestorTareas struct {
	tareas  map[int]*Tarea
	nextID  int
	archivo string
}

// NewGestorTareas crea un nuevo gestor
func NewGestorTareas(archivo string) *GestorTareas {
	gestor := &GestorTareas{
		tareas:  make(map[int]*Tarea),
		nextID:  1,
		archivo: archivo,
	}
	gestor.CargarDesdeArchivo()
	return gestor
}

// AgregarTarea añade una nueva tarea
func (g *GestorTareas) AgregarTarea(descripcion, categoria string) int {
	id := g.nextID
	g.tareas[id] = NewTarea(id, descripcion, categoria)
	g.nextID++
	g.GuardarEnArchivo()
	return id
}

// ObtenerTarea devuelve una tarea por ID
func (g *GestorTareas) ObtenerTarea(id int) (*Tarea, error) {
	tarea, existe := g.tareas[id]
	if !existe {
		return nil, fmt.Errorf("tarea con ID %d no encontrada", id)
	}
	return tarea, nil
}

// ListarTareas devuelve todas las tareas
func (g *GestorTareas) ListarTareas() []*Tarea {
	tareas := make([]*Tarea, 0, len(g.tareas))
	for _, tarea := range g.tareas {
		tareas = append(tareas, tarea)
	}

	// Ordenar por ID
	sort.Slice(tareas, func(i, j int) bool {
		return tareas[i].ID < tareas[j].ID
	})

	return tareas
}

// ListarTareasPorEstado devuelve tareas filtradas por estado
func (g *GestorTareas) ListarTareasPorEstado(estado EstadoTarea) []*Tarea {
	var resultado []*Tarea
	for _, tarea := range g.tareas {
		if tarea.Estado == estado {
			resultado = append(resultado, tarea)
		}
	}

	sort.Slice(resultado, func(i, j int) bool {
		return resultado[i].ID < resultado[j].ID
	})

	return resultado
}

// ListarTareasPorCategoria devuelve tareas filtradas por categoría
func (g *GestorTareas) ListarTareasPorCategoria(categoria string) []*Tarea {
	var resultado []*Tarea
	for _, tarea := range g.tareas {
		if tarea.Categoria == categoria {
			resultado = append(resultado, tarea)
		}
	}

	sort.Slice(resultado, func(i, j int) bool {
		return resultado[i].ID < resultado[j].ID
	})

	return resultado
}

// EliminarTarea elimina una tarea por ID
func (g *GestorTareas) EliminarTarea(id int) error {
	if _, existe := g.tareas[id]; !existe {
		return fmt.Errorf("tarea con ID %d no encontrada", id)
	}
	delete(g.tareas, id)
	g.GuardarEnArchivo()
	return nil
}

// ObtenerCategorias devuelve la lista de categorías únicas
func (g *GestorTareas) ObtenerCategorias() []string {
	categoriasMap := make(map[string]bool)
	for _, tarea := range g.tareas {
		categoriasMap[tarea.Categoria] = true
	}

	categorias := make([]string, 0, len(categoriasMap))
	for categoria := range categoriasMap {
		categorias = append(categorias, categoria)
	}

	sort.Strings(categorias)
	return categorias
}

// GuardarEnArchivo guarda las tareas en un archivo JSON
func (g *GestorTareas) GuardarEnArchivo() error {
	type TareaAlmacen struct {
		ID                int       `json:"id"`
		Descripcion       string    `json:"descripcion"`
		Estado            int       `json:"estado"`
		FechaCreacion     time.Time `json:"fecha_creacion"`
		FechaModificacion time.Time `json:"fecha_modificacion"`
		Categoria         string    `json:"categoria"`
	}

	tareasAlmacen := make([]TareaAlmacen, 0, len(g.tareas))
	for _, tarea := range g.tareas {
		tareasAlmacen = append(tareasAlmacen, TareaAlmacen{
			ID:                tarea.ID,
			Descripcion:       tarea.Descripcion,
			Estado:            int(tarea.Estado),
			FechaCreacion:     tarea.FechaCreacion,
			FechaModificacion: tarea.FechaModificacion,
			Categoria:         tarea.Categoria,
		})
	}

	data := struct {
		Tareas []TareaAlmacen `json:"tareas"`
		NextID int            `json:"next_id"`
	}{
		Tareas: tareasAlmacen,
		NextID: g.nextID,
	}

	fileData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(g.archivo, fileData, 0644)
}

// CargarDesdeArchivo carga las tareas desde un archivo JSON
func (g *GestorTareas) CargarDesdeArchivo() {
	data, err := os.ReadFile(g.archivo)
	if err != nil {
		return // Archivo no existe, empezar vacío
	}

	var almacen struct {
		Tareas []struct {
			ID                int       `json:"id"`
			Descripcion       string    `json:"descripcion"`
			Estado            int       `json:"estado"`
			FechaCreacion     time.Time `json:"fecha_creacion"`
			FechaModificacion time.Time `json:"fecha_modificacion"`
			Categoria         string    `json:"categoria"`
		} `json:"tareas"`
		NextID int `json:"next_id"`
	}

	if err := json.Unmarshal(data, &almacen); err != nil {
		fmt.Printf("Error cargando archivo: %v\n", err)
		return
	}

	g.tareas = make(map[int]*Tarea)
	for _, tareaAlmacen := range almacen.Tareas {
		tarea := &Tarea{
			ID:                tareaAlmacen.ID,
			Descripcion:       tareaAlmacen.Descripcion,
			Estado:            EstadoTarea(tareaAlmacen.Estado),
			FechaCreacion:     tareaAlmacen.FechaCreacion,
			FechaModificacion: tareaAlmacen.FechaModificacion,
			Categoria:         tareaAlmacen.Categoria,
		}
		g.tareas[tareaAlmacen.ID] = tarea
	}
	g.nextID = almacen.NextID
}
