package orders

import (
	"context"

	"google.golang.org/grpc"

	"service-courier/internal/infrastructure/gateway/orders/pb"
)

type client interface {
	GetOrders(ctx context.Context, in *pb.GetOrdersRequest, opts ...grpc.CallOption) (*pb.GetOrdersResponse, error)
	GetOrderById(ctx context.Context, in *pb.GetOrderByIdRequest, opts ...grpc.CallOption) (*pb.GetOrderByIdResponse, error)
}
