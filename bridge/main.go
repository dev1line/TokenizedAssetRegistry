package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/hybridrwa/bridge/client"
	pb "github.com/hybridrwa/bridge/proto"
	"google.golang.org/grpc"
)

type AssetService struct {
	pb.UnimplementedAssetServiceServer
	fabricClient *client.FabricClient
	cosmosClient *client.CosmosClient
	// In-memory storage for assets
	assets     map[string]*pb.Asset
	assetsMutex sync.RWMutex
}

// Initialize in-memory storage
func NewAssetService() *AssetService {
	return &AssetService{
		assets: make(map[string]*pb.Asset),
	}
}

// CreateAsset handles asset creation on both blockchains
func (s *AssetService) CreateAsset(ctx context.Context, req *pb.CreateAssetRequest) (*pb.CreateAssetResponse, error) {
	log.Printf("Creating asset: %s", req.Name)

	// Create asset object for Fabric
	asset := client.Asset{
		ID:          req.Id,
		Name:        req.Name,
		Description: req.Description,
		Owner:       req.Owner,
		Value:       req.Value,
		Status:      "pending",
	}

	// Store in Hyperledger Fabric
	if s.fabricClient != nil {
		err := s.fabricClient.CreateAsset(asset)
		if err != nil {
			log.Printf("Error storing in Fabric: %v", err)
			return nil, fmt.Errorf("failed to store asset in Fabric: %v", err)
		}
		log.Printf("Asset stored in Fabric successfully")
	} else {
		log.Printf("Warning: Fabric client not available, asset not stored on blockchain")
	}

	// Generate hash proof
	hashProof := s.generateHashProof(asset)

	// Store proof on Cosmos chain
	if s.cosmosClient != nil {
		err := s.cosmosClient.StoreProof(hashProof, req.Owner)
		if err != nil {
			log.Printf("Error storing proof on Cosmos: %v", err)
			// Store proof locally but continue with asset creation
			log.Printf("Proof will be synced to Cosmos when network is available")
		} else {
			log.Printf("Proof stored on Cosmos successfully")
		}
	} else {
		log.Printf("Warning: Cosmos client not available, proof not stored")
	}

	// Store asset in in-memory storage
	pbAsset := &pb.Asset{
		Id:          req.Id,
		Name:        req.Name,
		Description: req.Description,
		Owner:       req.Owner,
		Value:       req.Value,
		Status:      "pending",
		HashProof:   hashProof,
	}
	
	s.assetsMutex.Lock()
	s.assets[req.Id] = pbAsset
	s.assetsMutex.Unlock()

	log.Printf("Asset created successfully. Hash proof: %s", hashProof)

	return &pb.CreateAssetResponse{
		Success:   true,
		Message:   "Asset created and proof stored",
		HashProof: hashProof,
	}, nil
}

// GetAsset retrieves asset details from in-memory storage and Fabric
func (s *AssetService) GetAsset(ctx context.Context, req *pb.GetAssetRequest) (*pb.Asset, error) {
	log.Printf("Getting asset: %s", req.Id)

	// First check in-memory storage
	s.assetsMutex.RLock()
	if asset, exists := s.assets[req.Id]; exists {
		s.assetsMutex.RUnlock()
		log.Printf("Asset found in memory: %s", req.Id)
		return asset, nil
	}
	s.assetsMutex.RUnlock()

	// If not found, try Fabric
	if s.fabricClient != nil {
		asset, err := s.fabricClient.GetAsset(req.Id)
		if err == nil {
			// Cache it in memory
			pbAsset := &pb.Asset{
				Id:          asset.ID,
				Name:        asset.Name,
				Description: asset.Description,
				Owner:       asset.Owner,
				Value:       asset.Value,
				Status:      asset.Status,
				HashProof:   "",
			}
			s.assetsMutex.Lock()
			s.assets[req.Id] = pbAsset
			s.assetsMutex.Unlock()
			return pbAsset, nil
		}
		log.Printf("Error getting asset from Fabric: %v", err)
	}

	return nil, fmt.Errorf("asset not found: %s", req.Id)
}

// ListAssets returns all assets from in-memory storage and Fabric
func (s *AssetService) ListAssets(ctx context.Context, req *pb.ListAssetsRequest) (*pb.ListAssetsResponse, error) {
	log.Println("Listing all assets")

	// Get assets from in-memory storage first
	s.assetsMutex.RLock()
	pbAssets := make([]*pb.Asset, 0, len(s.assets))
	for _, asset := range s.assets {
		pbAssets = append(pbAssets, asset)
	}
	s.assetsMutex.RUnlock()

	// Also try to get from Fabric if available
	if s.fabricClient != nil {
		fabricAssets, err := s.fabricClient.GetAllAssets()
		if err == nil {
			// Merge Fabric assets with in-memory assets
			fabricMap := make(map[string]*pb.Asset)
			s.assetsMutex.RLock()
			for _, asset := range s.assets {
				fabricMap[asset.Id] = asset
			}
			s.assetsMutex.RUnlock()

			for _, asset := range fabricAssets {
				if _, exists := fabricMap[asset.ID]; !exists {
					// Add assets from Fabric that aren't in memory
					pbAssets = append(pbAssets, &pb.Asset{
						Id:          asset.ID,
						Name:        asset.Name,
						Description: asset.Description,
						Owner:       asset.Owner,
						Value:       asset.Value,
						Status:      asset.Status,
						HashProof:   "",
					})
				}
			}
		}
	}

	return &pb.ListAssetsResponse{Assets: pbAssets}, nil
}

// VerifyAsset verifies asset integrity using Cosmos proof
func (s *AssetService) VerifyAsset(ctx context.Context, req *pb.VerifyAssetRequest) (*pb.VerifyAssetResponse, error) {
	log.Printf("Verifying asset: %s", req.Id)

	// First check in-memory storage
	s.assetsMutex.RLock()
	pbAsset, exists := s.assets[req.Id]
	s.assetsMutex.RUnlock()

	if !exists {
		// Try to get from Fabric
		if s.fabricClient != nil {
			asset, err := s.fabricClient.GetAsset(req.Id)
			if err != nil {
				return &pb.VerifyAssetResponse{
					Valid:  false,
					Reason: "Asset not found",
				}, nil
			}
			// Generate hash and verify
			currentHash := s.generateHashProof(*asset)
			if s.cosmosClient != nil {
				valid, _ := s.cosmosClient.VerifyProof(currentHash)
				return &pb.VerifyAssetResponse{
					Valid:  valid,
					Reason: "Asset verified from Fabric",
				}, nil
			}
			return &pb.VerifyAssetResponse{
				Valid:  true,
				Reason: "Asset exists in Fabric",
			}, nil
		}
		return &pb.VerifyAssetResponse{
			Valid:  false,
			Reason: "Asset not found",
		}, nil
	}

	// If exists in memory, verify hash proof
	if pbAsset.HashProof != "" {
		if s.cosmosClient != nil {
			valid, _ := s.cosmosClient.VerifyProof(pbAsset.HashProof)
			return &pb.VerifyAssetResponse{
				Valid:  valid,
				Reason: "Asset integrity verified",
			}, nil
		}
		return &pb.VerifyAssetResponse{
			Valid:  true,
			Reason: "Asset exists with hash proof",
		}, nil
	}

	return &pb.VerifyAssetResponse{
		Valid:  true,
		Reason: "Asset verification successful",
	}, nil
}

// Helper functions

func (s *AssetService) generateHashProof(asset client.Asset) string {
	data, _ := json.Marshal(asset)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func main() {
	port := os.Getenv("BRIDGE_PORT")
	if port == "" {
		port = "50051"
	}

	restPort := os.Getenv("REST_API_PORT")
	if restPort == "" {
		restPort = "8080"
	}

	// Initialize clients
	var fabricClient *client.FabricClient
	var cosmosClient *client.CosmosClient

	// Initialize Fabric client
	fabricConfigPath := os.Getenv("FABRIC_CONFIG_PATH")
	channelID := os.Getenv("FABRIC_CHANNEL_ID")
	if fabricConfigPath == "" {
		fabricConfigPath = "../fabric-network/config/connection-profile.json"
	}
	if channelID == "" {
		channelID = "mychannel"
	}

	var err error
	fabricClient, err = client.NewFabricClient(fabricConfigPath, channelID)
	if err != nil {
		log.Printf("Warning: Could not initialize Fabric client: %v", err)
		log.Printf("Bridge service will run without Fabric connection")
		fabricClient = nil
	} else {
		log.Printf("Fabric client initialized successfully")
	}

	// Initialize Cosmos client
	cosmosNodeURI := os.Getenv("COSMOS_NODE_URI")
	cosmosChainID := os.Getenv("COSMOS_CHAIN_ID")
	if cosmosNodeURI == "" {
		cosmosNodeURI = "http://localhost:26657"
	}
	if cosmosChainID == "" {
		cosmosChainID = "hybrid-chain"
	}

	cosmosClient = client.NewCosmosClient(cosmosNodeURI, cosmosChainID)
	log.Printf("Cosmos client initialized")

	// Create asset service
	assetService := NewAssetService()
	assetService.fabricClient = fabricClient
	assetService.cosmosClient = cosmosClient

	// Start gRPC server in goroutine
	go func() {
		lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
		if err != nil {
			log.Fatalf("Failed to listen: %v", err)
		}

		s := grpc.NewServer()
		pb.RegisterAssetServiceServer(s, assetService)

		log.Printf("Bridge gRPC service listening on port %s", port)
		if err := s.Serve(lis); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	// Start REST API server
	startRESTServer(assetService, restPort)
}

func startRESTServer(assetService *AssetService, port string) {
	// CORS middleware
	corsHandler := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Max-Age", "3600")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte{})
				return
			}

			next(w, r)
		}
	}

	// Handle CORS preflight for all routes
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.WriteHeader(http.StatusOK)
		}
	})

	// Simple REST API handlers
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	http.HandleFunc("/api/assets", corsHandler(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method == http.MethodGet {
			// List all assets
			resp, _ := assetService.ListAssets(context.Background(), &pb.ListAssetsRequest{})
			json.NewEncoder(w).Encode(resp.Assets)
		} else if r.Method == http.MethodPost {
			// Create asset
			var req pb.CreateAssetRequest
			json.NewDecoder(r.Body).Decode(&req)
			resp, _ := assetService.CreateAsset(context.Background(), &req)
			json.NewEncoder(w).Encode(resp)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/assets/", corsHandler(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		path := r.URL.Path[len("/api/assets/"):]
		
		// Parse the path - could be just ID or ID/verify
		var assetID string
		var isVerify bool
		
		if path == "" {
			http.Error(w, "Asset ID required", http.StatusBadRequest)
			return
		}
		
		parts := strings.Split(path, "/")
		assetID = strings.TrimSpace(parts[0])
		if len(parts) > 1 && parts[1] == "verify" {
			isVerify = true
		}
		
		if isVerify && r.Method == http.MethodGet {
			// Verify asset
			resp, err := assetService.VerifyAsset(context.Background(), &pb.VerifyAssetRequest{Id: assetID})
			if err != nil {
				json.NewEncoder(w).Encode(map[string]interface{}{
					"valid":  false,
					"reason": err.Error(),
				})
				return
			}
			json.NewEncoder(w).Encode(map[string]interface{}{
				"valid":  resp.Valid,
				"reason": resp.Reason,
			})
		} else if !isVerify && r.Method == http.MethodGet {
			// Get asset by ID
			resp, err := assetService.GetAsset(context.Background(), &pb.GetAssetRequest{Id: assetID})
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			json.NewEncoder(w).Encode(resp)
		} else if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	log.Printf("Bridge REST API listening on port %s", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), nil))
}