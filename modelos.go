package biblioteca

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// RecursoDigital define el comportamiento común para elementos del sistema en este caso de polimorfismo.
type RecursoDigital interface {
	MostrarDetalle() string
	ObtenerID() string
}

// Librodigital encapsula los datos de un libro digital mediante campos privados.
type Librodigital struct {
	id             string
	titulo         string
	autor          string
	formato        string
	disponibilidad bool
}

// NewLibrodigital crea un libro digital disponible.
func NewLibrodigital(id, titulo, autor, formato string) *Librodigital {
	return &Librodigital{
		id:             id,
		titulo:         titulo,
		autor:          autor,
		formato:        formato,
		disponibilidad: true,
	}
}

func (l *Librodigital) ObtenerID() string {
	return l.id
}

func (l *Librodigital) GetTitulo() string {
	return l.titulo
}

func (l *Librodigital) EstaDisponible() bool {
	return l.disponibilidad
}

func (l *Librodigital) CambiarDisponibilidad(estado bool) {
	l.disponibilidad = estado
}

func (l *Librodigital) MostrarDetalle() string {
	estado := "Disponible"
	if !l.disponibilidad {
		estado = "En Prestamo"
	}
	return fmt.Sprintf("[E-BOOK %s] '%s' por %s (%s) - Estado: %s", l.id, l.titulo, l.autor, l.formato, estado)
}

// Usuario encapsula la información y el rol
type Usuario struct {
	id     string
	nombre string
	rol    string
}

func NewUsuario(id, nombre, rol string) *Usuario {
	return &Usuario{
		id:     id,
		nombre: nombre,
		rol:    rol,
	}
}

func (u *Usuario) ObtenerID() string {
	return u.id
}

func (u *Usuario) GetNombre() string {
	return u.nombre
}

func (u *Usuario) GetRol() string {
	return u.rol
}

func (u *Usuario) MostrarDetalle() string {
	return fmt.Sprintf("[USUARIO %s] %s | Rol asignado: %s", u.id, u.nombre, u.rol)
}

var claveSecreta = []byte("superusuariobilbioteca") // Clave secreta para firmar los tokens JWT

// GenerarTokenSesion crea un token JWT con los datos y el rol del usuario.
func (u *Usuario) GenerarTokenSesion() (string, error) {
	if u.rol == "" {
		return "", errors.New("El Usuario aun no tiene un rol Asignado")
	}

	claims := jwt.MapClaims{
		"usuario_id": u.id,
		"nombre":     u.nombre,
		"rol":        u.rol,
		"exp":        time.Now().Add(time.Hour * 2).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(claveSecreta)
}
