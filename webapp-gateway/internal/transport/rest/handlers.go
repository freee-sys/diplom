package rest

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "bnet/core/proto/bnet/virtual/v1"
)

type Handlers struct {
	grpcClient pb.VirtualNeServiceClient
}

func NewHandlers(grpcAddr string) (*Handlers, error) {
	conn, err := grpc.NewClient(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &Handlers{
		grpcClient: pb.NewVirtualNeServiceClient(conn),
	}, nil
}

func (h *Handlers) CreateVirtualNe(w http.ResponseWriter, r *http.Request) {
	var req CreateVirtualNeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	protoElement, err := req.Element.ToProto()
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid element data", err)
		return
	}

	grpcReq := &pb.CreateVirtualNeRequest{Element: protoElement}
	resp, err := h.grpcClient.CreateVirtualNe(r.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC CreateVirtualNe error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create virtual ne", err)
		return
	}

	respondJSON(w, http.StatusCreated, FromProto(resp.GetElement()))
}

func (h *Handlers) UpdateVirtualNe(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if _, err := uuid.Parse(id); err != nil {
		respondError(w, http.StatusBadRequest, "invalid id format", err)
		return
	}

	var req UpdateVirtualNeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	protoElement, err := req.Element.ToProto()
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid element data", err)
		return
	}
	protoElement.Id = id

	grpcReq := &pb.UpdateVirtualNeRequest{
		Id:      id,
		Element: protoElement,
	}
	resp, err := h.grpcClient.UpdateVirtualNe(r.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC UpdateVirtualNe error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to update virtual ne", err)
		return
	}

	respondJSON(w, http.StatusOK, FromProto(resp.GetElement()))
}

func (h *Handlers) DeleteVirtualNe(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if _, err := uuid.Parse(id); err != nil {
		respondError(w, http.StatusBadRequest, "invalid id format", err)
		return
	}

	grpcReq := &pb.DeleteVirtualNeRequest{Id: id}
	_, err := h.grpcClient.DeleteVirtualNe(r.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC DeleteVirtualNe error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to delete virtual ne", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) GetVirtualNe(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if _, err := uuid.Parse(id); err != nil {
		respondError(w, http.StatusBadRequest, "invalid id format", err)
		return
	}

	grpcReq := &pb.GetVirtualNeRequest{Id: id}
	resp, err := h.grpcClient.GetVirtualNe(r.Context(), grpcReq)
	if err != nil {
		log.Printf("gRPC GetVirtualNe error: %v", err)
		respondError(w, http.StatusNotFound, "virtual ne not found", err)
		return
	}

	respondJSON(w, http.StatusOK, FromProto(resp.GetElement()))
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

func respondError(w http.ResponseWriter, status int, message string, err error) {
	log.Printf("error: %s: %v", message, err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{
		Error:   message,
		Message: err.Error(),
	})
}

