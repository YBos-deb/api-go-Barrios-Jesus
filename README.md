# API de Control de Almacén de Repuestos Automotrices

- **Nombre:** Jesús Barrios
- **Cédula:** 29769993
- **Modelo de Negocio:** Control de Almacén de Repuestos Automotrices 

## Descripción del Proyecto
Este proyecto es una API REST básica desarrollada en Go que expone un endpoint para consultar el inventario de repuestos automotrices almacenados en memoria.

## Estructura del Modelo (Struct)
- `id` (int): Identificador único del repuesto.
- `sku` (string): Código único de inventario.
- `descripcion` (string): Nombre o detalle del repuesto.
- `stock` (int): Cantidad disponible en almacén.
- `precio` (float64): Valor unitario del repuesto.

## Cómo ejecutar el proyecto

1. Asegúrate de tener [Go](https://go.dev/dl/) instalado en tu sistema.
2. Clona o descarga este repositorio.
3. Abre una terminal en la carpeta del proyecto.
4. Ejecuta el siguiente comando para iniciar el servidor:
   ```bash
   go run main.go