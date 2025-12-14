package scooter

import (
	"context"
	"fmt"
	api "scooterwebservice/pkg/api/proto/scooter"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	api.UnimplementedScooterServiceServer
	scooter Repository
}

func NewHandler(scooter Repository) *Handler {
	return &Handler{
		scooter: scooter,
	}
}

func toProtoStatus(status string) api.ScooterStatus {
	switch status {
	case StatusAvailable:
		return api.ScooterStatus_AVAILABLE
	case StatusRented:
		return api.ScooterStatus_RENTED
	case StatusBroken:
		return api.ScooterStatus_BROKEN
	default:
		return api.ScooterStatus_UNKNOWN
	}
}

func fromProtoStatus(status api.ScooterStatus) string {
	switch status {
	case api.ScooterStatus_AVAILABLE:
		return StatusAvailable
	case api.ScooterStatus_RENTED:
		return StatusRented
	case api.ScooterStatus_BROKEN:
		return StatusBroken
	default:
		return StatusUnknown
	}
}

func toProtoScooter(s *Scooter) *api.Scooter {
	return &api.Scooter{
		Id:            s.ID,
		Name:          s.Name,
		CurrentCharge: s.CurrentCharge,
		Latitude:      s.Latitude,
		Longitude:     s.Longitude,
		Status:        toProtoStatus(s.Status),
	}
}

// Создание самоката
func (h *Handler) Create(ctx context.Context, req *api.CreateScooterRequest) (*api.CreateScooterResponse, error) {
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "scooter's name cannot be empty")
	}
	if req.CurrentCharge < 0 || req.CurrentCharge > 100 {
		return nil, status.Error(codes.InvalidArgument, "current charge can only be an integer between 0 and 100")
	}
	if req.Latitude < -90 || req.Latitude > 90 {
		return nil, status.Error(codes.InvalidArgument, "latitude can be between -90 and 90")
	}
	if req.Longitude < -180 || req.Longitude > 180 {
		return nil, status.Error(codes.InvalidArgument, "longitude can be between -180 and 180")
	}

	id := uuid.New().String()

	scooter := &Scooter{ID: id, Name: req.Name, CurrentCharge: req.CurrentCharge,
		Latitude: req.Latitude, Longitude: req.Longitude, Status: StatusAvailable}

	err := h.scooter.Create(ctx, scooter)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprint(err))
	}

	return &api.CreateScooterResponse{Id: id, Success: true}, nil
}

// Получение информации про самокат
func (h *Handler) Get(ctx context.Context, req *api.GetScooterRequest) (*api.GetScooterResponse, error) {
	scooter, err := h.scooter.Get(ctx, req.Id)
	if err != nil {
		if err == ErrScooterNotFound {
			return &api.GetScooterResponse{
				Scooter: nil,
			}, nil
		}
		return nil, status.Error(codes.Internal, fmt.Sprint(err))
	}

	return &api.GetScooterResponse{
		Scooter: toProtoScooter(scooter),
	}, nil
}

func (h *Handler) GetAllAvailable(ctx context.Context, req *api.GetAllAvailableRequest) (*api.GetAllAvailableResponse, error) {
	scooters, err := h.scooter.GetAllAvailable(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprint(err))
	}

	protoScooters := make([]*api.Scooter, 0, len(scooters))
	for _, scooter := range scooters {
		protoScooters = append(protoScooters, toProtoScooter(scooter))
	}

	return &api.GetAllAvailableResponse{
		Scooters: protoScooters,
	}, nil
}

func (h *Handler) Update(ctx context.Context, req *api.UpdateScooterRequest) (*api.UpdateScooterResponse, error) {
	scooter, err := h.scooter.Get(ctx, req.Id)
	if err != nil {
		if err == ErrScooterNotFound {
			return nil, status.Error(codes.NotFound, "scooter not found")
		}
		return nil, status.Error(codes.Internal, fmt.Sprint(err))
	}
	if req.Name != nil {
		scooter.Name = *req.Name
	}
	if req.CurrentCharge != nil {
		scooter.CurrentCharge = *req.CurrentCharge
	}
	if req.Latitude != nil {
		scooter.Latitude = *req.Latitude
	}
	if req.Longitude != nil {
		scooter.Longitude = *req.Longitude
	}
	if req.Status != nil {
		scooter.Status = fromProtoStatus(*req.Status)
	}

	err = h.scooter.Update(ctx, scooter)

	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprint(err))
	}
	return &api.UpdateScooterResponse{Success: true}, nil
}

func (h *Handler) Delete(ctx context.Context, req *api.DeleteScooterRequest) (*api.DeleteScooterResponse, error) {
	err := h.scooter.Delete(ctx, req.Id)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprint(err))
	}

	return &api.DeleteScooterResponse{Success: true}, nil
}

func (h *Handler) UpdateStatus(ctx context.Context, req *api.UpdateScooterStatusRequest) (*api.UpdateScooterStatusResponse, error) {
	err := h.scooter.UpdateStatus(ctx, req.Id, fromProtoStatus(req.Status))
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprint(err))
	}

	return &api.UpdateScooterStatusResponse{Success: true}, nil
}

func (h *Handler) UpdateLocation(ctx context.Context, req *api.UpdateScooterLocationRequest) (*api.UpdateScooterLocationResponse, error) {
	err := h.scooter.UpdateLocation(ctx, req.Id, req.Latitude, req.Longitude)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprint(err))
	}

	return &api.UpdateScooterLocationResponse{Success: true}, nil
}
