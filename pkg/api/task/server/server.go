package server

import (
	"log"
	"net/http"

	api "github.com/err0x01/go_final_project/pkg/api/task"
	"github.com/gorilla/mux"
)

type Server struct {
	port   string
	webDir string
}

func New(port, webDir string) *Server {
	return &Server{
		port:   port,
		webDir: webDir,
	}
}

func (s *Server) StarServer() error {
	r := mux.NewRouter()

	api.Init(r)

	r.PathPrefix("/").Handler(http.FileServer(http.Dir(s.webDir)))

	log.Printf("The server is running on http://localhost:%s", s.port)

	return http.ListenAndServe(":"+s.port, r)
}
