package grpc

import (
	"context"

	fleetv1 "github.com/ColdZERIO/deepcore-contracts/gen/go/fleet/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	fleetv1.UnimplementedFleetServiceServer
}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) GetDrone(ctx context.Context, req *fleetv1.GetDroneRequest) (*fleetv1.GetDroneResponse, error) {
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "invalid drone id")
	}

	if req.GetId() != "miner-01" {
		return nil, status.Error(codes.NotFound, "drone not found")
	}

	return &fleetv1.GetDroneResponse{
		Drone: &fleetv1.Drone{
			Id:              "miner-01",
			Name:            "Atlas",
			Type:            fleetv1.DroneType_DRONE_TYPE_MINING,
			Status:          fleetv1.DroneStatus_DRONE_STATUS_DOCKED,
			BatteryPercent:  100,
			CargoCapacityKg: 500,
			CurrentCargoKg:  0,
		},
	}, nil
}
