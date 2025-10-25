package main

import (
	"os"
	"testing"
)

// TestNewGestorTareas prueba la creación de un nuevo gestor
func TestNewGestorTareas(t *testing.T) {
	// Usar archivo temporal para pruebas
	archivoTemp := "test_tareas.json"
	defer os.Remove(archivoTemp) // Limpiar después de la prueba

	gestor := NewGestorTareas(archivoTemp)

	if gestor == nil {
		t.Error("NewGestorTareas() no debería devolver nil")
	}

	if gestor.nextID != 1 {
		t.Errorf("nextID debería ser 1, pero es %d", gestor.nextID)
	}

	if len(gestor.tareas) != 0 {
		t.Errorf("El gestor debería empezar vacío, pero tiene %d tareas", len(gestor.tareas))
	}

	if gestor.archivo != archivoTemp {
		t.Errorf("Archivo debería ser '%s', pero es '%s'", archivoTemp, gestor.archivo)
	}
}

// TestAgregarTarea prueba agregar tareas
func TestAgregarTarea(t *testing.T) {
	archivoTemp := "test_agregar.json"
	defer os.Remove(archivoTemp)

	gestor := NewGestorTareas(archivoTemp)

	// Test 1: Agregar primera tarea
	id1 := gestor.AgregarTarea("Estudiar para el examen", "Universidad")
	if id1 != 1 {
		t.Errorf("Primer ID debería ser 1, pero es %d", id1)
	}

	if len(gestor.tareas) != 1 {
		t.Errorf("Debería tener 1 tarea, pero tiene %d", len(gestor.tareas))
	}

	// Test 2: Agregar segunda tarea
	id2 := gestor.AgregarTarea("Comprar leche", "Casa")
	if id2 != 2 {
		t.Errorf("Segundo ID debería ser 2, pero es %d", id2)
	}

	if len(gestor.tareas) != 2 {
		t.Errorf("Debería tener 2 tareas, pero tiene %d", len(gestor.tareas))
	}

	// Test 3: Verificar contenido de la primera tarea
	tarea1, err := gestor.ObtenerTarea(1)
	if err != nil {
		t.Errorf("Error obteniendo tarea 1: %v", err)
	}

	if tarea1.Descripcion != "Estudiar para el examen" {
		t.Errorf("Descripción incorrecta. Esperada: 'Estudiar para el examen', Obtenida: '%s'", tarea1.Descripcion)
	}

	if tarea1.Categoria != "Universidad" {
		t.Errorf("Categoría incorrecta. Esperada: 'Universidad', Obtenida: '%s'", tarea1.Categoria)
	}

	if tarea1.Estado != Pendiente {
		t.Errorf("Estado inicial debería ser Pendiente, pero es %v", tarea1.Estado)
	}
}

// TestObtenerTarea prueba obtener tareas existentes y no existentes
func TestObtenerTarea(t *testing.T) {
	archivoTemp := "test_obtener.json"
	defer os.Remove(archivoTemp)

	gestor := NewGestorTareas(archivoTemp)
	gestor.AgregarTarea("Tarea de prueba", "Test")

	// Test 1: Obtener tarea existente
	tarea, err := gestor.ObtenerTarea(1)
	if err != nil {
		t.Errorf("Error obteniendo tarea existente: %v", err)
	}

	if tarea.ID != 1 {
		t.Errorf("ID de tarea debería ser 1, pero es %d", tarea.ID)
	}

	// Test 2: Obtener tarea no existente
	_, err = gestor.ObtenerTarea(999)
	if err == nil {
		t.Error("Debería devolver error al obtener tarea no existente")
	}

	errorEsperado := "tarea con ID 999 no encontrada"
	if err.Error() != errorEsperado {
		t.Errorf("Mensaje de error incorrecto. Esperado: '%s', Obtenido: '%s'", errorEsperado, err.Error())
	}
}

// TestListarTareas prueba listar todas las tareas
func TestListarTareas(t *testing.T) {
	archivoTemp := "test_listar.json"
	defer os.Remove(archivoTemp)

	gestor := NewGestorTareas(archivoTemp)

	// Test 1: Listar cuando no hay tareas
	tareas := gestor.ListarTareas()
	if len(tareas) != 0 {
		t.Errorf("Debería devolver 0 tareas, pero devolvió %d", len(tareas))
	}

	// Test 2: Listar después de agregar tareas
	gestor.AgregarTarea("Tarea 1", "Cat1")
	gestor.AgregarTarea("Tarea 2", "Cat2")
	gestor.AgregarTarea("Tarea 3", "Cat1")

	tareas = gestor.ListarTareas()
	if len(tareas) != 3 {
		t.Errorf("Debería devolver 3 tareas, pero devolvió %d", len(tareas))
	}

	// Verificar que estén ordenadas por ID
	if tareas[0].ID != 1 || tareas[1].ID != 2 || tareas[2].ID != 3 {
		t.Error("Las tareas deberían estar ordenadas por ID")
	}
}

// TestListarTareasPorEstado prueba filtrar por estado
func TestListarTareasPorEstado(t *testing.T) {
	archivoTemp := "test_estado.json"
	defer os.Remove(archivoTemp)

	gestor := NewGestorTareas(archivoTemp)

	// Agregar tareas con diferentes estados
	id1 := gestor.AgregarTarea("Pendiente 1", "Test")
	id2 := gestor.AgregarTarea("Pendiente 2", "Test")
	id3 := gestor.AgregarTarea("Completada 1", "Test")

	// Marcar una como completada
	tarea3, _ := gestor.ObtenerTarea(id3)
	tarea3.MarcarCompletada()

	// Marcar una como cancelada
	tarea2, _ := gestor.ObtenerTarea(id2)
	tarea2.MarcarCancelada()

	// Test: Listar pendientes
	pendientes := gestor.ListarTareasPorEstado(Pendiente)
	if len(pendientes) != 1 {
		t.Errorf("Debería haber 1 tarea pendiente, pero hay %d", len(pendientes))
	}
	if pendientes[0].ID != id1 {
		t.Errorf("La tarea pendiente debería ser ID %d, pero es ID %d", id1, pendientes[0].ID)
	}

	// Test: Listar completadas
	completadas := gestor.ListarTareasPorEstado(Completada)
	if len(completadas) != 1 {
		t.Errorf("Debería haber 1 tarea completada, pero hay %d", len(completadas))
	}

	// Test: Listar canceladas
	canceladas := gestor.ListarTareasPorEstado(Cancelada)
	if len(canceladas) != 1 {
		t.Errorf("Debería haber 1 tarea cancelada, pero hay %d", len(canceladas))
	}
}

// TestListarTareasPorCategoria prueba filtrar por categoría
func TestListarTareasPorCategoria(t *testing.T) {
	archivoTemp := "test_categoria.json"
	defer os.Remove(archivoTemp)

	gestor := NewGestorTareas(archivoTemp)

	gestor.AgregarTarea("Tarea 1", "Trabajo")
	gestor.AgregarTarea("Tarea 2", "Casa")
	gestor.AgregarTarea("Tarea 3", "Trabajo")
	gestor.AgregarTarea("Tarea 4", "Personal")

	// Test: Filtrar por categoría Trabajo
	tareasTrabajo := gestor.ListarTareasPorCategoria("Trabajo")
	if len(tareasTrabajo) != 2 {
		t.Errorf("Debería haber 2 tareas de Trabajo, pero hay %d", len(tareasTrabajo))
	}

	// Test: Filtrar por categoría inexistente
	tareasInexistente := gestor.ListarTareasPorCategoria("Inexistente")
	if len(tareasInexistente) != 0 {
		t.Errorf("Debería haber 0 tareas de categoría inexistente, pero hay %d", len(tareasInexistente))
	}
}

// TestEliminarTarea prueba eliminar tareas
func TestEliminarTarea(t *testing.T) {
	archivoTemp := "test_eliminar.json"
	defer os.Remove(archivoTemp)

	gestor := NewGestorTareas(archivoTemp)

	// Agregar algunas tareas
	gestor.AgregarTarea("Tarea a eliminar", "Test")
	gestor.AgregarTarea("Tarea a mantener", "Test")

	// Test 1: Eliminar tarea existente
	err := gestor.EliminarTarea(1)
	if err != nil {
		t.Errorf("Error eliminando tarea existente: %v", err)
	}

	if len(gestor.tareas) != 1 {
		t.Errorf("Debería quedar 1 tarea, pero hay %d", len(gestor.tareas))
	}

	// Verificar que la tarea eliminada ya no existe
	_, err = gestor.ObtenerTarea(1)
	if err == nil {
		t.Error("La tarea eliminada no debería existir")
	}

	// Test 2: Eliminar tarea no existente
	err = gestor.EliminarTarea(999)
	if err == nil {
		t.Error("Debería devolver error al eliminar tarea no existente")
	}
}

// TestObtenerCategorias prueba obtener lista de categorías únicas
func TestObtenerCategorias(t *testing.T) {
	archivoTemp := "test_categorias.json"
	defer os.Remove(archivoTemp)

	gestor := NewGestorTareas(archivoTemp)

	// Test 1: Sin tareas
	categorias := gestor.ObtenerCategorias()
	if len(categorias) != 0 {
		t.Errorf("Debería haber 0 categorías, pero hay %d", len(categorias))
	}

	// Test 2: Con tareas de diferentes categorías
	gestor.AgregarTarea("T1", "Trabajo")
	gestor.AgregarTarea("T2", "Casa")
	gestor.AgregarTarea("T3", "Trabajo") // Duplicada
	gestor.AgregarTarea("T4", "Personal")

	categorias = gestor.ObtenerCategorias()
	if len(categorias) != 3 {
		t.Errorf("Debería haber 3 categorías únicas, pero hay %d", len(categorias))
	}

	// Verificar que estén ordenadas alfabéticamente
	if categorias[0] != "Casa" || categorias[1] != "Personal" || categorias[2] != "Trabajo" {
		t.Errorf("Categorías deberían estar ordenadas: %v", categorias)
	}
}

// TestGuardarYCargarArchivo prueba la persistencia en archivo
func TestGuardarYCargarArchivo(t *testing.T) {
	archivoTemp := "test_persistencia.json"
	defer os.Remove(archivoTemp)

	// Crear primer gestor y agregar tareas
	gestor1 := NewGestorTareas(archivoTemp)
	gestor1.AgregarTarea("Tarea persistente 1", "Test")
	gestor1.AgregarTarea("Tarea persistente 2", "Test")

	// Marcar una como completada
	tarea1, _ := gestor1.ObtenerTarea(1)
	tarea1.MarcarCompletada()

	// Guardar explícitamente
	err := gestor1.GuardarEnArchivo()
	if err != nil {
		t.Fatalf("Error guardando archivo: %v", err)
	}

	// Crear segundo gestor (debería cargar los datos)
	gestor2 := NewGestorTareas(archivoTemp)

	// Verificar que cargó las tareas correctamente
	if len(gestor2.tareas) != 2 {
		t.Errorf("Debería haber cargado 2 tareas, pero hay %d", len(gestor2.tareas))
	}

	// Verificar una tarea específica
	tareaCargada, err := gestor2.ObtenerTarea(1)
	if err != nil {
		t.Errorf("Error obteniendo tarea cargada: %v", err)
	}

	if tareaCargada.Descripcion != "Tarea persistente 1" {
		t.Errorf("Descripción incorrecta después de cargar. Esperada: 'Tarea persistente 1', Obtenida: '%s'", tareaCargada.Descripcion)
	}

	if tareaCargada.Estado != Completada {
		t.Errorf("Estado incorrecto después de cargar. Esperado: Completada, Obtenido: %v", tareaCargada.Estado)
	}

	// Verificar nextID
	if gestor2.nextID != 3 {
		t.Errorf("nextID debería ser 3 después de cargar, pero es %d", gestor2.nextID)
	}
}

// TestEstadosTarea prueba los métodos de cambio de estado
func TestEstadosTarea(t *testing.T) {
	archivoTemp := "test_estados.json"
	defer os.Remove(archivoTemp)

	gestor := NewGestorTareas(archivoTemp)
	id := gestor.AgregarTarea("Tarea de prueba", "Test")
	tarea, _ := gestor.ObtenerTarea(id)

	// Test: Marcar como completada
	tarea.MarcarCompletada()
	if tarea.Estado != Completada {
		t.Error("Debería estar Completada después de MarcarCompletada()")
	}

	// Test: Marcar como pendiente
	tarea.MarcarPendiente()
	if tarea.Estado != Pendiente {
		t.Error("Debería estar Pendiente después de MarcarPendiente()")
	}

	// Test: Marcar como cancelada
	tarea.MarcarCancelada()
	if tarea.Estado != Cancelada {
		t.Error("Debería estar Cancelada después de MarcarCancelada()")
	}

	// Test: Actualizar descripción
	nuevaDesc := "Nueva descripción"
	tarea.ActualizarDescripcion(nuevaDesc)
	if tarea.Descripcion != nuevaDesc {
		t.Errorf("Descripción debería ser '%s', pero es '%s'", nuevaDesc, tarea.Descripcion)
	}

	// Test: Actualizar categoría
	nuevaCat := "Nueva categoría"
	tarea.ActualizarCategoria(nuevaCat)
	if tarea.Categoria != nuevaCat {
		t.Errorf("Categoría debería ser '%s', pero es '%s'", nuevaCat, tarea.Categoria)
	}
}
