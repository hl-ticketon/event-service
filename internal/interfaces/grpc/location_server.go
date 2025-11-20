package grpc

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/hl-ticketon/common/entities"
	pb "github.com/hl-ticketon/common/proto/location"
	"github.com/hl-ticketon/common/utils"

	"github.com/hl-ticketon/event-service/internal/application/location"
	"github.com/hl-ticketon/event-service/internal/domain/seat"
)

type LocationServer struct {
	service *location.Service
	pb.UnimplementedLocationServiceServer
}

func NewLocationServer(service *location.Service) *LocationServer {
	return &LocationServer{
		service: service,
	}
}

func (s *LocationServer) CreateLocation(ctx context.Context, req *pb.CreateLocationRequest) (*pb.CreateLocationResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	resp, err := s.service.CreateLocation(ctx, location.CreateLocationReq{
		Name:                req.GetName(),
		Address:             req.GetAddress(),
		Latitude:            req.Latitude,
		Longitude:           req.Longitude,
		OwnerOrganizationId: entities.NewIDPtrFromStringPtr(req.OwnerOrganizationId),
		ActorID:             entities.NewIDPtrFromStringPtr(req.ActorId),
		Seats: func() []location.CreateLocationReqSeat {
			seats := make([]location.CreateLocationReqSeat, 0, len(req.GetSeats()))
			for _, s := range req.GetSeats() {
				seats = append(seats, location.CreateLocationReqSeat{
					Type:   seat.SeatTypeFromString(s.Type.String()),
					Name:   s.Name,
					Row:    s.Row,
					Number: s.Number,
				})
			}
			return seats
		}(),
	})
	if err != nil {
		return nil, err
	}

	return &pb.CreateLocationResponse{
		LocationId: resp.String(),
	}, nil
}
func (s *LocationServer) ListLocations(ctx context.Context, req *pb.ListLocationsRequest) (*pb.ListLocationsResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	locations, count, err := s.service.ListLocations(ctx, location.ListLocationsReq{
		PageSize:   req.PageNumber,
		PageNumber: req.PageSize,
	})
	if err != nil {
		return nil, err
	}

	return &pb.ListLocationsResponse{
		Locations: func() []*pb.ListLocationsResponse_Location {
			locs := make([]*pb.ListLocationsResponse_Location, 0, len(*locations))
			for _, l := range *locations {
				var ownerOrganizationId string
				if l.OwnerOrganizationID != nil {
					ownerOrganizationId = l.OwnerOrganizationID.String()
				}
				locs = append(locs, &pb.ListLocationsResponse_Location{
					Id:                  l.ID.String(),
					Name:                l.Name,
					Address:             l.Address,
					Latitude:            l.Latitude,
					Longitude:           l.Longitude,
					OwnerOrganizationId: &ownerOrganizationId,
					Capacity:            l.Capacity,
					ImageUrls:           l.ImageURLs,
					CreatedAt:           utils.TimeToTimestampPtr(&l.CreatedAt),
					UpdatedAt:           utils.TimeToTimestampPtr(&l.UpdatedAt),
					DeletedAt:           utils.TimeToTimestampPtr(l.DeletedAt),
				})
			}
			return locs
		}(),
		TotalCount: *count,
	}, nil
}
func (s *LocationServer) GetLocationByID(ctx context.Context, req *pb.GetLocationByIDRequest) (*pb.GetLocationByIDResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	location, err := s.service.GetLocationByID(ctx, entities.NewIDFromStringMust(req.LocationId))
	if err != nil {
		return nil, err
	}

	var ownerOrganizationId string
	if location.OwnerOrganizationID != nil {
		ownerOrganizationId = location.OwnerOrganizationID.String()
	}
	return &pb.GetLocationByIDResponse{
		Location: &pb.GetLocationByIDResponse_Location{
			Id:        location.ID.String(),
			Name:      location.Name,
			Address:   location.Address,
			Latitude:  location.Latitude,
			Longitude: location.Longitude,
			Capacity:  location.Capacity,
			Seats: func() []*pb.GetLocationByIDResponse_Location_Seat {
				if location.Seats == nil {
					return nil
				}
				seats := make([]*pb.GetLocationByIDResponse_Location_Seat, 0, len(*location.Seats))
				for _, s := range *location.Seats {
					seats = append(seats, &pb.GetLocationByIDResponse_Location_Seat{
						Id:     s.ID.String(),
						Type:   pb.SeatType(pb.SeatType_value[string(s.Type)]),
						Name:   s.Name,
						Row:    s.Row,
						Number: s.Number,
					})
				}
				return seats
			}(),
			OwnerOrganizationId: &ownerOrganizationId,
			ImageUrls:           location.ImageURLs,
			CreatedAt:           utils.TimeToTimestampPtr(&location.CreatedAt),
			UpdatedAt:           utils.TimeToTimestampPtr(&location.UpdatedAt),
			DeletedAt:           utils.TimeToTimestampPtr(location.DeletedAt),
		},
	}, nil
}
func (s *LocationServer) DeleteLocation(ctx context.Context, req *pb.DeleteLocationRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	var actorID *entities.ID
	if req.ActorId != nil {
		id := entities.NewIDFromStringMust(*req.ActorId)
		actorID = &id
	}
	if err := s.service.DeleteLocation(ctx, location.DeleteLocationReq{
		ID:      entities.NewIDFromStringMust(req.LocationId),
		ActorID: actorID,
	}); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
