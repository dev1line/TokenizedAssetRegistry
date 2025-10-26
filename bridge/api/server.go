package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	pb "github.com/hybridrwa/bridge/proto"
	"google.golang.org/grpc"
)

type APIServer struct {
	grpcClient pb.AssetServiceClient
}

func NewAPIServer(conn *grpc.ClientConn) *APIServer {
	return &APIServer{
		grpcClient: pb.NewAssetServiceClient(conn),
	}
}

func (s *APIServer) Start(port string) {
	http.HandleFunc("/api/assets", s.handleAssets)
	http.HandleFunc("/api/assets/", s.handleAssetByID)
	http.HandleFunc("/health", s.handleHealth)

	log.Printf("REST API server listening on port %s", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), nil))
}

func (s *APIServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *APIServer) handleAssets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.listAssets(w, r)
	case http.MethodPost:
		s.createAsset(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *APIServer) handleAssetByID(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/api/assets/"):]

	switch r.Method {
	case http.MethodGet:
		s.getAsset(w, r, id)
	case http.MethodPut:
		http.Error(w, "Not implemented", http.StatusNotImplemented)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *APIServer) createAsset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Owner       string `json:"owner"`
		Value       string `json:"value"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	pbReq := &pb.CreateAssetRequest{
		Id:          req.ID,
		Name:        req.Name,
		Description: req.Description,
		Owner:       req.Owner,
		Value:       req.Value,
	}

	resp, err := s.grpcClient.CreateAsset(context.Background(), pbReq)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s *APIServer) listAssets(w http.ResponseWriter, r *http.Request) {
	resp, err := s.grpcClient.ListAssets(context.Background(), &pb.ListAssetsRequest{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp.Assets)
}

func (s *APIServer) getAsset(w http.ResponseWriter, r *http.Request, id string) {
	resp, err := s.grpcClient.GetAsset(context.Background(), &pb.GetAssetRequest{Id: id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

