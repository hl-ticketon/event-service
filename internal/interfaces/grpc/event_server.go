package grpc

import (
	"context"

	"github.com/hl-ticketon/common/entities"
	pb "github.com/hl-ticketon/common/proto/event"
	"github.com/hl-ticketon/common/utils"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/hl-ticketon/event-service/internal/application/event"
)

type EventServer struct {
	service *event.Service
	pb.UnimplementedEventServiceServer
}

func NewEventServer(service *event.Service) *EventServer {
	return &EventServer{
		service: service,
	}
}

func (s *EventServer) CreateEvent(ctx context.Context, req *pb.CreateEventRequest) (*pb.CreateEventResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	resp, err := s.service.CreateEvent(ctx, event.CreateEventReq{
		ActorID:        entities.NewIDPtrFromStringPtr(req.ActorId),
		Name:           req.Name,
		Description:    req.Description,
		LocationID:     entities.NewIDFromStringMust(req.LocationId),
		OrganizationID: entities.NewIDFromStringMust(req.OrganizationId),
		EventSessions: func() []event.CreateEventSessionReq {
			sessions := make([]event.CreateEventSessionReq, 0, len(req.GetEventSessions()))
			for _, es := range req.EventSessions {
				sessions = append(sessions, event.CreateEventSessionReq{
					StartTime:        utils.TimestampPtrToTimePtr(es.StartTime),
					EndTime:          utils.TimestampPtrToTimePtr(es.EndTime),
					StartSellingTime: utils.TimestampPtrToTimePtr(es.StartSellingTime),
					EndSellingTime:   utils.TimestampPtrToTimePtr(es.EndSellingTime),
					SeatGroups: func() []event.CreateSeatGroupReq {
						seatGroups := make([]event.CreateSeatGroupReq, 0, len(es.GetSeatGroups()))
						for _, sg := range es.SeatGroups {
							seatGroups = append(seatGroups, event.CreateSeatGroupReq{
								Name:        sg.Name,
								PriceInTiyn: sg.PriceInTiyn,
								SeatIDs: func() []entities.ID {
									seatIDs := make([]entities.ID, 0, len(sg.GetSeatIds()))
									for _, idStr := range sg.SeatIds {
										seatIDs = append(seatIDs, entities.NewIDFromStringMust(idStr))
									}
									return seatIDs
								}(),
							})
						}
						return seatGroups
					}(),
				})
			}
			return sessions
		}(),
	})
	if err != nil {
		return nil, err
	}

	return &pb.CreateEventResponse{
		EventId: resp.String(),
	}, nil
}

func (s *EventServer) ListEvents(ctx context.Context, req *pb.ListEventsRequest) (*pb.ListEventsResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	events, count, err := s.service.ListEvents(ctx, event.ListEventsReq{
		PageSize:   req.PageSize,
		PageNumber: req.PageNumber,
	})
	if err != nil {
		return nil, err
	}

	return &pb.ListEventsResponse{
		Events: func() []*pb.ListEventsResponse_Event {
			evs := make([]*pb.ListEventsResponse_Event, 0, len(*events))
			for _, e := range *events {
				evs = append(evs, &pb.ListEventsResponse_Event{
					Id:             e.ID.String(),
					Name:           e.Name,
					Description:    e.Description,
					LocationId:     e.LocationID.String(),
					OrganizationId: e.OrganizationID.String(),
					CreatedAt:      utils.TimeToTimestampPtr(&e.CreatedAt),
					UpdatedAt:      utils.TimeToTimestampPtr(&e.UpdatedAt),
					DeletedAt:      utils.TimeToTimestampPtr(e.DeletedAt),
				})
			}
			return evs
		}(),
		TotalCount: *count,
	}, nil
}

func (s *EventServer) GetEventByID(ctx context.Context, req *pb.GetEventByIDRequest) (*pb.GetEventByIDResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	event, err := s.service.GetEventByID(ctx, entities.NewIDFromStringMust(req.EventId))
	if err != nil {
		return nil, err
	}

	return &pb.GetEventByIDResponse{
		Event: &pb.GetEventByIDResponse_Event{
			Id:             event.ID.String(),
			Name:           event.Name,
			Description:    event.Description,
			LocationId:     event.LocationID.String(),
			OrganizationId: event.OrganizationID.String(),
			CreatedAt:      utils.TimeToTimestampPtr(&event.CreatedAt),
			UpdatedAt:      utils.TimeToTimestampPtr(&event.UpdatedAt),
			DeletedAt:      utils.TimeToTimestampPtr(event.DeletedAt),
		},
	}, nil
}

func (s *EventServer) DeleteEvent(ctx context.Context, req *pb.DeleteEventRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	if err := s.service.DeleteEvent(ctx, event.DeleteEventReq{
		ID:      entities.NewIDFromStringMust(req.EventId),
		ActorID: entities.NewIDPtrFromStringPtr(req.ActorId),
	}); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
