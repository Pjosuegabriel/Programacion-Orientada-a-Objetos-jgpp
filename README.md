# Programacion-Orientada-a-Objetos-jgpp
Trabajos de POO 
# Sistema de Gestión de Libros Electrónicos (Biblioteca Digital)
## Principales Funcionalidades y Conceptos Aplicados
Estructuras de datos en Go: Uso de arreglos de tamaño fijo para formatos soportados, *slices* dinámicos para el catálogo de libros y mapas para la búsqueda rápida de usuarios por ID.
Programación Orientada a Objetos en Go:**

Encapsulación: Campos privados en las estructuras con métodos controlados de lectura y actualización.
Polimorfismo: Interfaz implementada por distintas entidades del sistema.
Autenticación y Seguridad: Generación de tokens de sesión "JWT" al registrar préstamos de libros según el rol del usuario.
Concurrencia con Goroutines:** Verificación concurrente de disponibilidad en el catálogo sincronizada, además de auditoría en segundo plano al confirmar cada préstamo.
Servicios Web REST y Serialización JSON:** Implementación de 8 endpoints HTTP que reciben y devuelven estructuras serializadas en formato JSON
