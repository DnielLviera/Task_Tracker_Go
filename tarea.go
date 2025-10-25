package main

import "time"

// EstadoTarea define los posibles estados de una tarea
type EstadoTarea int

const (
	Pendiente EstadoTarea = iota
	Completada
	Cancelada
)

// String convierte el estado a string
func (e EstadoTarea) String() string {
	switch e {
	case Pendiente:
		return "Pendiente"
	case Completada:
		return "Completada"
	case Cancelada:
		return "Cancelada"
	default:
		return "Desconocido"
	}
}

// Tarea representa una tarea en el sistema
type Tarea struct {
	ID                int
	Descripcion       string
	Estado            EstadoTarea
	FechaCreacion     time.Time
	FechaModificacion time.Time
	Categoria         string
}

// NewTarea crea una nueva tarea
func NewTarea(id int, descripcion, categoria string) *Tarea {
	now := time.Now()
	return &Tarea{
		ID:                id,
		Descripcion:       descripcion,
		Estado:            Pendiente,
		FechaCreacion:     now,
		FechaModificacion: now,
		Categoria:         categoria,
	}
}

// MarcarCompletada cambia el estado a completada
func (t *Tarea) MarcarCompletada() {
	t.Estado = Completada
	t.FechaModificacion = time.Now()
}

// MarcarCancelada cambia el estado a cancelada
func (t *Tarea) MarcarCancelada() {
	t.Estado = Cancelada
	t.FechaModificacion = time.Now()
}

// MarcarPendiente cambia el estado a pendiente
func (t *Tarea) MarcarPendiente() {
	t.Estado = Pendiente
	t.FechaModificacion = time.Now()
}

// ActualizarDescripcion modifica la descripción
func (t *Tarea) ActualizarDescripcion(nuevaDesc string) {
	t.Descripcion = nuevaDesc
	t.FechaModificacion = time.Now()
}

// ActualizarCategoria modifica la categoría
func (t *Tarea) ActualizarCategoria(nuevaCategoria string) {
	t.Categoria = nuevaCategoria
	t.FechaModificacion = time.Now()
}
