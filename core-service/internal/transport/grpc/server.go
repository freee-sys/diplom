package grpc

import (
    "context"

    "github.com/google/uuid"
    "google.golang.org/protobuf/types/known/emptypb"
    "google.golang.org/protobuf/types/known/timestamppb"

    pb "bnet/core/proto/bnet/virtual/v1"
    "bnet/core/internal/domain"
    "bnet/core/internal/service"
)

type Server struct {
    pb.UnimplementedVirtualNeServiceServer
    svc *service.VirtualNeService
}

func NewServer(svc *service.VirtualNeService) *Server {
    return &Server{svc: svc}
}

func (s *Server) CreateVirtualNe(ctx context.Context, req *pb.CreateVirtualNeRequest) (*pb.VirtualNeResponse, error) {
    entity, err := s.svc.Create(ctx, fromProto(req.GetElement()))
    if err != nil {
        return nil, err
    }
    return &pb.VirtualNeResponse{Element: toProto(entity)}, nil
}

func (s *Server) UpdateVirtualNe(ctx context.Context, req *pb.UpdateVirtualNeRequest) (*pb.VirtualNeResponse, error) {
    id, err := uuid.Parse(req.GetId())
    if err != nil {
        return nil, err
    }
    entity, err := s.svc.Update(ctx, id, fromProto(req.GetElement()))
    if err != nil {
        return nil, err
    }
    return &pb.VirtualNeResponse{Element: toProto(entity)}, nil
}

func (s *Server) DeleteVirtualNe(ctx context.Context, req *pb.DeleteVirtualNeRequest) (*emptypb.Empty, error) {
    id, err := uuid.Parse(req.GetId())
    if err != nil {
        return nil, err
    }
    if err := s.svc.Delete(ctx, id); err != nil {
        return nil, err
    }
    return &emptypb.Empty{}, nil
}

func (s *Server) GetVirtualNe(ctx context.Context, req *pb.GetVirtualNeRequest) (*pb.VirtualNeResponse, error) {
    id, err := uuid.Parse(req.GetId())
    if err != nil {
        return nil, err
    }
    entity, err := s.svc.Get(ctx, id)
    if err != nil {
        return nil, err
    }
    return &pb.VirtualNeResponse{Element: toProto(entity)}, nil
}

func fromProto(element *pb.VirtualNetworkElement) domain.VirtualNetworkElement {
    if element == nil {
        return domain.VirtualNetworkElement{}
    }
    interfaces := make([]domain.VirtualInterface, 0, len(element.GetInterfaces()))
    for _, iface := range element.GetInterfaces() {
        var id uuid.UUID
        if parsed, err := uuid.Parse(iface.GetId()); err == nil {
            id = parsed
        }
        interfaces = append(interfaces, domain.VirtualInterface{
            ID:            id,
            Name:          iface.GetName(),
            Type:          iface.GetType(),
            BandwidthMbps: iface.GetBandwidthMbps(),
            MTU:           iface.GetMtu(),
            MAC:           iface.GetMac(),
            Description:   iface.GetDescription(),
        })
    }
    id, _ := uuid.Parse(element.GetId())
    groupID, _ := uuid.Parse(element.GetGroupId())

    return domain.VirtualNetworkElement{
        ID:          id,
        GroupID:     groupID,
        Name:        element.GetName(),
        IPAddress:   element.GetIpAddress(),
        Vendor:      element.GetVendor(),
        Model:       element.GetModel(),
        Type:        element.GetType(),
        Description: element.GetDescription(),
        Interfaces:  interfaces,
    }
}

func toProto(entity *domain.VirtualNetworkElement) *pb.VirtualNetworkElement {
    if entity == nil {
        return nil
    }
    interfaces := make([]*pb.VirtualInterface, 0, len(entity.Interfaces))
    for _, iface := range entity.Interfaces {
        interfaces = append(interfaces, &pb.VirtualInterface{
            Id:            iface.ID.String(),
            Name:          iface.Name,
            Type:          iface.Type,
            BandwidthMbps: iface.BandwidthMbps,
            Mtu:           iface.MTU,
            Mac:           iface.MAC,
            Description:   iface.Description,
        })
    }

    element := &pb.VirtualNetworkElement{
        Id:          entity.ID.String(),
        GroupId:     entity.GroupID.String(),
        Name:        entity.Name,
        IpAddress:   entity.IPAddress,
        Vendor:      entity.Vendor,
        Model:       entity.Model,
        Type:        entity.Type,
        Description: entity.Description,
        Interfaces:  interfaces,
    }
    if !entity.CreatedAt.IsZero() {
        element.CreatedAt = timestamppb.New(entity.CreatedAt)
    }
    if !entity.UpdatedAt.IsZero() {
        element.UpdatedAt = timestamppb.New(entity.UpdatedAt)
    }
    return element
}
