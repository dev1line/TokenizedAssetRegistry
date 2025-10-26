package types

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

// QueryServer is the server API for Query service
type QueryServer interface {
	// Proof gets a specific proof by hash
	Proof(context.Context, *QueryProofRequest) (*QueryProofResponse, error)
}

// UnimplementedQueryServer must be embedded to have forward compatible implementations
type UnimplementedQueryServer struct {
}

func (UnimplementedQueryServer) Proof(context.Context, *QueryProofRequest) (*QueryProofResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method Proof not implemented")
}

// RegisterQueryServer registers the query service
func RegisterQueryServer(s grpc.ServiceRegistrar, srv QueryServer) {
	s.RegisterService(&Query_ServiceDesc, srv)
}

// Query_ServiceDesc is the grpc.ServiceDesc for Query service
var Query_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "proofofexistence.Query",
	HandlerType: (*QueryServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "Proof",
			Handler:    _Query_Proof_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "proofofexistence/query.proto",
}

func _Query_Proof_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(QueryProofRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(QueryServer).Proof(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/proofofexistence.Query/Proof",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(QueryServer).Proof(ctx, req.(*QueryProofRequest))
	}
	return interceptor(ctx, in, info, handler)
}
