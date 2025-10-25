package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("=== GESTOR DE TAREAS AVANZADO ===")
	fmt.Println("Escribe 'ayuda' para ver los comandos disponibles")
	fmt.Println("Escribe 'salir' para terminar el programa")

	// Crear gestor y manejador de comandos
	gestor := NewGestorTareas("tareas.json")
	manejador := NewManejadorComandos(gestor)

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("\n> ")
		entrada, _ := reader.ReadString('\n')
		entrada = strings.TrimSpace(entrada)

		if !manejador.EjecutarComando(entrada) {
			fmt.Println("¡Hasta luego!")
			break
		}
	}
}
