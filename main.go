package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// PASO 2: Modelar el Struct con etiquetas JSON
// Etiqueta json en minúscula para la respuesta API.
type Repuesto struct {
	ID          int     `json:"id"`
	SKU         string  `json:"sku"`
	Descripcion string  `json:"descripcion"`
	Stock       int     `json:"stock"`
	Precio      float64 `json:"precio"`
}

// PASO 3: Crear el Slice global en memoria
// Se declara fuera del main() con 3 registros de ejemplo precargados.
var repuestos = []Repuesto{
	{ID: 1, SKU: "BRM-001", Descripcion: "Pastillas de Freno Delanteras", Stock: 45, Precio: 35.50},
	{ID: 2, SKU: "FLT-099", Descripcion: "Filtro de Aceite Motor 1.8L", Stock: 120, Precio: 12.99},
	{ID: 3, SKU: "ACE-050", Descripcion: "Aceite Sintético 5W-30", Stock: 30, Precio: 28.00},
}

// PASO 4: Programar el endpoint GET /recursos
func handlerRecursos(w http.ResponseWriter, r *http.Request) {
	// Opcional pero recomendado: Validar que solo sea método GET
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Configurar la cabecera Content-Type
	w.Header().Set("Content-Type", "application/json")

	// Serializar el Slice global y enviarlo como respuesta
	err := json.NewEncoder(w).Encode(repuestos)
	if err != nil {
		http.Error(w, "Error al serializar JSON", http.StatusInternalServerError)
		return
	}
}

func main() {
	// Registrar el endpoint
	http.HandleFunc("/recursos", handlerRecursos)

	// PASO 5: Levantar el servidor en el puerto :8080
	fmt.Println("Servidor corriendo en: http://localhost:8080/recursos")
	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}
