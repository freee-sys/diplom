package rest

import (
	"github.com/gorilla/mux"
	ws "bnet/webapp-gateway/internal/transport/websocket"
)

func NewRouter(handlers *Handlers, hub *ws.Hub) *mux.Router {
	r := mux.NewRouter()

	api := r.PathPrefix("/api/v1").Subrouter()

	api.HandleFunc("/ne/virtual", handlers.CreateVirtualNe).Methods("POST")
	api.HandleFunc("/ne/virtual/{id}", handlers.UpdateVirtualNe).Methods("PUT")
	api.HandleFunc("/ne/virtual/{id}", handlers.DeleteVirtualNe).Methods("DELETE")
	api.HandleFunc("/ne/{id}", handlers.GetVirtualNe).Methods("GET")

	r.HandleFunc("/ws", hub.HandleWebSocket)

	return r
}

