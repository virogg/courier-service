package orders

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"

	vo "service-courier/internal/domain/valueobjects"
	"service-courier/internal/infrastructure/gateway/orders/pb"
)

type Gateway struct {
	conn   *grpc.ClientConn
	client client
}

func NewGateway(address string) (*Gateway, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Gateway{
		conn:   conn,
		client: pb.NewOrdersServiceClient(conn),
	}, nil
}

func (g *Gateway) GetOrders(ctx context.Context, from time.Time) ([]Order, error) {
	req := &pb.GetOrdersRequest{
		From: timestamppb.New(from),
	}

	resp, err := g.client.GetOrders(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %w", err)
	}

	orders := make([]Order, 0, len(resp.Orders))
	for _, o := range resp.Orders {
		orders = append(orders, Order{
			ID:        o.Id,
			CreatedAt: o.CreatedAt.AsTime(),
		})
	}

	return orders, nil
}

func (g *Gateway) GetOrderStatus(ctx context.Context, orderID string) (vo.OrderStatus, error) {
	req := &pb.GetOrderByIdRequest{
		Id: orderID,
	}

	resp, err := g.client.GetOrderById(ctx, req)
	if err != nil {
		return "", fmt.Errorf("failed to get order by id: %w", err)
	}

	if resp.Order == nil {
		return "", fmt.Errorf("order %s not found", orderID)
	}

	return vo.OrderStatus(resp.Order.Status), nil
}

func (g *Gateway) Close() error {
	if g.conn != nil {
		return g.conn.Close()
	}
	return nil
}
