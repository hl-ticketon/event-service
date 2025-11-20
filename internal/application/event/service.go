package event

import (
	"context"
	"log/slog"
	"time"

	"github.com/hl-ticketon/common/apperrs"
	"github.com/hl-ticketon/common/entities"
	organizationpb "github.com/hl-ticketon/common/proto/organization"
	userpb "github.com/hl-ticketon/common/proto/user"
	"github.com/hl-ticketon/event-service/internal/domain/event"
)

type Repository interface {
	CreateEvent(ctx context.Context, name string, description string, locationID entities.ID, organizationID entities.ID, eventSessions []CreateEventSessionReq) (*entities.ID, error)
	ListEvents(ctx context.Context, pageSize int64, pageNumber int64) (events *[]event.Event, totalCount *int64, err error)
	GetEventByID(ctx context.Context, id entities.ID) (*event.Event, error)
	DeleteEvent(ctx context.Context, id entities.ID) error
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

type CreateEventReq struct {
	ActorID        *entities.ID
	Name           string
	Description    string
	LocationID     entities.ID
	OrganizationID entities.ID
	EventSessions  []CreateEventSessionReq
}

type CreateEventSessionReq struct {
	StartTime        *time.Time
	EndTime          *time.Time
	StartSellingTime *time.Time
	EndSellingTime   *time.Time
	SeatGroups       []CreateSeatGroupReq
}

type CreateSeatGroupReq struct {
	Name        string
	PriceInTiyn int64
	SeatIDs     []entities.ID
}

func (s *Service) CreateEvent(ctx context.Context, req CreateEventReq) (*entities.ID, *apperrs.AppError) {
	if req.ActorID != nil {
		role, err := s.organizationServiceClient.GetUserRoleInOrganization(ctx, &organizationpb.GetUserRoleInOrganizationRequest{
			OrganizationId: req.OrganizationID.String(),
			UserId:         req.ActorID.String(),
		})
		if err != nil {
			s.log.Error("failed to get user role in organization", slog.String("error", err.Error()))
			return nil, apperrs.New(apperrs.ErrCodeInternal, "failed to get user role in organization", err, nil)
		}
		if entities.NewUserRoleInOrganizationFromString(role.Role.String()) != entities.UserRoleInOrganizationAdmin && entities.NewUserRoleInOrganizationFromString(role.Role.String()) != entities.UserRoleInOrganizationOwner {
			return nil, apperrs.New(apperrs.ErrCodeForbidden, "user does not have permission to create event for this organization", nil, nil)
		}
	}

	resp, err := s.repository.CreateEvent(ctx, req.Name, req.Description, req.LocationID, req.OrganizationID, req.EventSessions)
	if err != nil {
		s.log.Error("failed to create event", slog.String("error", err.Error()))
		return nil, apperrs.New(apperrs.ErrCodeInternal, "failed to create event", err, nil)
	}

	return resp, nil
}

type ListEventsReq struct {
	PageSize   int64
	PageNumber int64
}

func (s *Service) ListEvents(ctx context.Context, req ListEventsReq) (Events *[]event.Event, TotalCount *int64, apperr *apperrs.AppError) {
	events, totalCount, err := s.repository.ListEvents(ctx, req.PageSize, req.PageNumber)
	if err != nil {
		s.log.Error("failed to list events", slog.String("error", err.Error()))
		return nil, nil, apperrs.New(apperrs.ErrCodeInternal, "failed to list events", err, nil)
	}

	return events, totalCount, nil
}

func (s *Service) GetEventByID(ctx context.Context, id entities.ID) (*event.Event, *apperrs.AppError) {
	event, err := s.repository.GetEventByID(ctx, id)
	if err != nil {
		s.log.Error("failed to get event by id", slog.String("error", err.Error()))
		return nil, apperrs.New(apperrs.ErrCodeInternal, "failed to get event by id", err, nil)
	}

	return event, nil
}

type DeleteEventReq struct {
	ID      entities.ID
	ActorID *entities.ID
}

func (s *Service) DeleteEvent(ctx context.Context, req DeleteEventReq) *apperrs.AppError {
	if req.ActorID != nil {
		event, err := s.repository.GetEventByID(ctx, req.ID)
		if err != nil {
			s.log.Error("failed to get event by id", slog.String("error", err.Error()))
			return apperrs.New(apperrs.ErrCodeInternal, "failed to get event by id", err, nil)
		}
		role, err := s.organizationServiceClient.GetUserRoleInOrganization(ctx, &organizationpb.GetUserRoleInOrganizationRequest{
			OrganizationId: event.OrganizationID.String(),
			UserId:         req.ActorID.String(),
		})
		if err != nil {
			s.log.Error("failed to get user role in organization", slog.String("error", err.Error()))
			return apperrs.New(apperrs.ErrCodeInternal, "failed to get user role in organization", err, nil)
		}
		if entities.NewUserRoleInOrganizationFromString(role.Role.String()) != entities.UserRoleInOrganizationAdmin && entities.NewUserRoleInOrganizationFromString(role.Role.String()) != entities.UserRoleInOrganizationOwner {
			return apperrs.New(apperrs.ErrCodeForbidden, "user does not have permission to delete event for this organization", nil, nil)
		}
	}

	err := s.repository.DeleteEvent(ctx, req.ID)
	if err != nil {
		s.log.Error("failed to delete event", slog.String("error", err.Error()))
		return apperrs.New(apperrs.ErrCodeInternal, "failed to delete event", err, nil)
	}

	return nil
}
