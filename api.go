package biblioteca

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Estructuras exportadas para serialización y deserialización JSON
type LibroJSON struct {
	ID         string `json:"id"`
	Titulo     string `json:"titulo"`
	Autor      string `json:"autor"`
	Formato    string `json:"formato"`
	Disponible bool   `json:"disponible"`
}

type UsuarioJSON struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Rol    string `json:"rol"`
}

type PrestamoRequest struct {
	LibroID   string `json:"libro_id"`
	UsuarioID string `json:"usuario_id"`
}

type PrestamoResponse struct {
	Mensaje   string    `json:"mensaje"`
	Libro     LibroJSON `json:"libro"`
	Usuario   string    `json:"usuario"`
	TokenJWT  string    `json:"token_jwt"`
	FechaHora string    `json:"fecha_hora"`
}

// ServidorBiblioteca gestiona los datos de forma segura para peticiones HTTP concurrentes
type ServidorBiblioteca struct {
	mu       sync.RWMutex
	catalogo []*Librodigital
	usuarios map[string]*Usuario
}

func NewServidorBiblioteca(catalogo []*Librodigital, usuarios map[string]*Usuario) *ServidorBiblioteca {
	return &ServidorBiblioteca{
		catalogo: catalogo,
		usuarios: usuarios,
	}
}

func (l *Librodigital) AJSON() LibroJSON {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return LibroJSON{
		ID:         l.id,
		Titulo:     l.titulo,
		Autor:      l.autor,
		Formato:    l.formato,
		Disponible: l.disponibilidad,
	}
}

func (u *Usuario) AJSON() UsuarioJSON {
	return UsuarioJSON{
		ID:     u.id,
		Nombre: u.nombre,
		Rol:    u.rol,
	}
}

func responderJSON(w http.ResponseWriter, codigo int, datos any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(datos)
}

// RegistrarRutas configura los 8 servicios web REST en JSON
func (s *ServidorBiblioteca) RegistrarRutas(mux *http.ServeMux) {
	mux.HandleFunc("/ebooks", s.manejarLibros)
	mux.HandleFunc("/ebooks/", s.manejarLibroPorID)
	mux.HandleFunc("/usuarios", s.manejarUsuarios)
	mux.HandleFunc("/prestamos", s.manejarPrestamos)
}

// Servicios 1 y 3: GET /ebooks (listar) y POST /ebooks (registrar)
func (s *ServidorBiblioteca) manejarLibros(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		lista := make([]LibroJSON, 0, len(s.catalogo))
		for _, libro := range s.catalogo {
			lista = append(lista, libro.AJSON())
		}
		s.mu.RUnlock()
		responderJSON(w, http.StatusOK, lista)

	case http.MethodPost:
		var req LibroJSON
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
			return
		}
		if req.ID == "" || req.Titulo == "" || req.Autor == "" || req.Formato == "" {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": "id, titulo, autor y formato son obligatorios"})
			return
		}

		s.mu.Lock()
		for _, existente := range s.catalogo {
			if strings.EqualFold(existente.ObtenerID(), req.ID) {
				s.mu.Unlock()
				responderJSON(w, http.StatusConflict, map[string]string{"error": "Ya existe un libro con ese ID"})
				return
			}
		}
		nuevo := NewLibrodigital(req.ID, req.Titulo, req.Autor, req.Formato)
		s.catalogo = append(s.catalogo, nuevo)
		s.mu.Unlock()

		responderJSON(w, http.StatusCreated, nuevo.AJSON())

	default:
		responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Método no permitido"})
	}
}

// Servicios 2, 4 y 5: GET /ebooks/{id}, PUT /ebooks/{id} y DELETE /ebooks/{id}
func (s *ServidorBiblioteca) manejarLibroPorID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/ebooks/")
	if id == "" {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "Debe indicar el ID del libro en la URL"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		defer s.mu.RUnlock()
		for _, libro := range s.catalogo {
			if strings.EqualFold(libro.ObtenerID(), id) {
				responderJSON(w, http.StatusOK, libro.AJSON())
				return
			}
		}
		responderJSON(w, http.StatusNotFound, map[string]string{"error": "Libro no encontrado"})

	case http.MethodPut:
		var req LibroJSON
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
			return
		}

		s.mu.Lock()
		defer s.mu.Unlock()
		for _, libro := range s.catalogo {
			if strings.EqualFold(libro.ObtenerID(), id) {
				libro.mu.Lock()
				if req.Titulo != "" {
					libro.titulo = req.Titulo
				}
				if req.Autor != "" {
					libro.autor = req.Autor
				}
				if req.Formato != "" {
					libro.formato = req.Formato
				}
				libro.disponibilidad = req.Disponible
				libro.mu.Unlock()

				responderJSON(w, http.StatusOK, libro.AJSON())
				return
			}
		}
		responderJSON(w, http.StatusNotFound, map[string]string{"error": "Libro no encontrado"})

	case http.MethodDelete:
		s.mu.Lock()
		defer s.mu.Unlock()
		for i, libro := range s.catalogo {
			if strings.EqualFold(libro.ObtenerID(), id) {
				s.catalogo = append(s.catalogo[:i], s.catalogo[i+1:]...)
				responderJSON(w, http.StatusOK, map[string]string{"mensaje": fmt.Sprintf("Libro %s eliminado correctamente", id)})
				return
			}
		}
		responderJSON(w, http.StatusNotFound, map[string]string{"error": "Libro no encontrado"})

	default:
		responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Método no permitido"})
	}
}

// Servicios 6 y 7: GET /usuarios (listar) y POST /usuarios (registrar)
func (s *ServidorBiblioteca) manejarUsuarios(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		lista := make([]UsuarioJSON, 0, len(s.usuarios))
		for _, u := range s.usuarios {
			lista = append(lista, u.AJSON())
		}
		s.mu.RUnlock()
		responderJSON(w, http.StatusOK, lista)

	case http.MethodPost:
		var req UsuarioJSON
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
			return
		}
		if req.ID == "" || req.Nombre == "" || req.Rol == "" {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": "id, nombre y rol son obligatorios"})
			return
		}

		s.mu.Lock()
		if _, existe := s.usuarios[req.ID]; existe {
			s.mu.Unlock()
			responderJSON(w, http.StatusConflict, map[string]string{"error": "Ya existe un usuario con ese ID"})
			return
		}
		nuevo := NewUsuario(req.ID, req.Nombre, req.Rol)
		s.usuarios[req.ID] = nuevo
		s.mu.Unlock()

		responderJSON(w, http.StatusCreated, nuevo.AJSON())

	default:
		responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Método no permitido"})
	}
}

// Servicio 8: POST /prestamos (registra préstamo, genera JWT y lanza goroutine de auditoría)
func (s *ServidorBiblioteca) manejarPrestamos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Método no permitido"})
		return
	}

	var req PrestamoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}

	s.mu.Lock()
	usuario, ok := s.usuarios[req.UsuarioID]
	if !ok {
		s.mu.Unlock()
		responderJSON(w, http.StatusNotFound, map[string]string{"error": "Usuario no encontrado"})
		return
	}

	var libroEncontrado *Librodigital
	for _, libro := range s.catalogo {
		if strings.EqualFold(libro.ObtenerID(), req.LibroID) {
			libroEncontrado = libro
			break
		}
	}
	if libroEncontrado == nil {
		s.mu.Unlock()
		responderJSON(w, http.StatusNotFound, map[string]string{"error": "Libro no encontrado"})
		return
	}

	if !libroEncontrado.EstaDisponible() {
		s.mu.Unlock()
		responderJSON(w, http.StatusConflict, map[string]string{"error": "El libro ya se encuentra en préstamo"})
		return
	}

	libroEncontrado.CambiarDisponibilidad(false)
	s.mu.Unlock()

	token, err := usuario.GenerarTokenSesion()
	if err != nil {
		responderJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	// Goroutine en segundo plano para registrar log/auditoría sin bloquear la respuesta HTTP
	go func(idLibro, titulo, idUsuario, nombreUsuario string) {
		fmt.Printf("[Goroutine API] Préstamo confirmado -> Libro: %s (%s) | Lector: %s (%s)\n",
			titulo, idLibro, nombreUsuario, idUsuario)
	}(libroEncontrado.ObtenerID(), libroEncontrado.GetTitulo(), usuario.ObtenerID(), usuario.GetNombre())

	resp := PrestamoResponse{
		Mensaje:   "Préstamo registrado con éxito",
		Libro:     libroEncontrado.AJSON(),
		Usuario:   usuario.GetNombre(),
		TokenJWT:  token,
		FechaHora: time.Now().Format(time.RFC3339),
	}
	responderJSON(w, http.StatusCreated, resp)
}
