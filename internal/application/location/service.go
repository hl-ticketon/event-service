package location

import (
	"context"
	"log/slog"

	"github.com/hl-ticketon/common/apperrs"
	"github.com/hl-ticketon/common/entities"
	organizationpb "github.com/hl-ticketon/common/proto/organization"
	userpb "github.com/hl-ticketon/common/proto/user"
	"github.com/hl-ticketon/event-service/internal/domain/location"
	"github.com/hl-ticketon/event-service/internal/domain/seat"
)

type Repository interface {
	CreateLocation(ctx context.Context, name string, address string, latitude *float64, longitude *float64, ownerOrganizationId *entities.ID, seats []CreateLocationReqSeat) (*entities.ID, error)
	ListLocations(ctx context.Context, pageSize int64, pageNumber int64) (locations *[]location.Location, totalCount *int64, err error)
	GetLocationByID(ctx context.Context, id entities.ID) (*location.Location, error)
	DeleteLocation(ctx context.Context, id entities.ID) error
}

type Service struct {
	log                       *slog.Logger
	repository                Repository
	userServiceClient         userpb.UserServiceClient
	organizationServiceClient organizationpb.OrganizationServiceClient
}

func NewService(log *slog.Logger, repository Repository, userServiceClient userpb.UserServiceClient, organizationServiceClient organizationpb.OrganizationServiceClient) *Service {
	return &Service{
		log:                       log,
		repository:                repository,
		userServiceClient:         userServiceClient,
		organizationServiceClient: organizationServiceClient,
	}
}

type CreateLocationReq struct {
	Name                string
	Address             string
	Latitude            *float64
	Longitude           *float64
	OwnerOrganizationId *entities.ID
	ActorID             *entities.ID
	Seats               []CreateLocationReqSeat
}

type CreateLocationReqSeat struct {
	Type   seat.SeatType
	Name   string
	Row    *int32
	Number *int32
}

func (s *Service) CreateLocation(ctx context.Context, req CreateLocationReq) (*entities.ID, *apperrs.AppError) {
	if req.ActorID != nil {
		if req.OwnerOrganizationId != nil {
			role, err := s.organizationServiceClient.GetUserRoleInOrganization(ctx, &organizationpb.GetUserRoleInOrganizationRequest{
				OrganizationId: req.OwnerOrganizationId.String(),
				UserId:         req.ActorID.String(),
			})
			if err != nil {
				s.log.Error("failed to get user role in organization", slog.String("error", err.Error()))
				return nil, apperrs.New(apperrs.ErrCodeInternal, "failed to get user role in organization", err, nil)
			}
			if entities.NewUserRoleInOrganizationFromString(role.Role.String()) != entities.UserRoleInOrganizationAdmin && entities.NewUserRoleInOrganizationFromString(role.Role.String()) != entities.UserRoleInOrganizationOwner {
				return nil, apperrs.New(apperrs.ErrCodeForbidden, "user does not have permission to create location for this organization", nil, nil)
			}
		}
	}

	resp, err := s.repository.CreateLocation(ctx, req.Name, req.Address, req.Latitude, req.Longitude, req.OwnerOrganizationId, req.Seats)
	if err != nil {
		s.log.Error("failed to create location", slog.String("error", err.Error()))
		return nil, apperrs.New(apperrs.ErrCodeInternal, "failed to create location", err, nil)
	}

	return resp, nil
}

type ListLocationsReq struct {
	PageSize   int64
	PageNumber int64
}

func (s *Service) ListLocations(ctx context.Context, req ListLocationsReq) (Locations *[]location.Location, TotalCount *int64, apperr *apperrs.AppError) {
	locations, totalCount, err := s.repository.ListLocations(ctx, req.PageSize, req.PageNumber)
	if err != nil {
		s.log.Error("failed to list locations", slog.String("error", err.Error()))
		return nil, nil, apperrs.New(apperrs.ErrCodeInternal, "failed to list locations", err, nil)
	}

	return locations, totalCount, nil
}

func (s *Service) GetLocationByID(ctx context.Context, id entities.ID) (*location.Location, *apperrs.AppError) {
	location, err := s.repository.GetLocationByID(ctx, id)
	if err != nil {
		s.log.Error("failed to get location by id", slog.String("error", err.Error()))
		return nil, apperrs.New(apperrs.ErrCodeInternal, "failed to get location by id", err, nil)
	}

	return location, nil
}

type DeleteLocationReq struct {
	ID      entities.ID
	ActorID *entities.ID
}

func (s *Service) DeleteLocation(ctx context.Context, req DeleteLocationReq) *apperrs.AppError {
	if req.ActorID != nil {
		loc, err := s.repository.GetLocationByID(ctx, req.ID)
		if err != nil {
			s.log.Error("failed to get location by id", slog.String("error", err.Error()))
			return apperrs.New(apperrs.ErrCodeInternal, "failed to get location by id", err, nil)
		}
		if loc.OwnerOrganizationID == nil {
			return apperrs.New(apperrs.ErrCodeForbidden, "location has no owner organization, cannot be deleted", nil, nil)
		}
	}

	err := s.repository.DeleteLocation(ctx, req.ID)
	if err != nil {
		s.log.Error("failed to delete location", slog.String("error", err.Error()))
		return apperrs.New(apperrs.ErrCodeInternal, "failed to delete location", err, nil)
	}

	return nil
}
