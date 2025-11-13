package rest

import (
	"time"

	"github.com/google/uuid"
	pb "bnet/core/proto/bnet/virtual/v1"
)

type VirtualInterfaceDTO struct {
	ID            string  `json:"id,omitempty"`
	Name          string  `json:"name"`
	Type          string  `json:"type"`
	BandwidthMbps float64 `json:"bandwidth_mbps,omitempty"`
	MTU           uint32  `json:"mtu,omitempty"`
	MAC           string  `json:"mac,omitempty"`
	Description   string  `json:"description,omitempty"`
}

type VirtualNetworkElementDTO struct {
	ID          string              `json:"id,omitempty"`
	GroupID     string              `json:"group_id,omitempty"`
	Name        string              `json:"name"`
	IPAddress   string              `json:"ip_address,omitempty"`
	Vendor      string              `json:"vendor,omitempty"`
	Model       string              `json:"model,omitempty"`
	Type        string              `json:"type"`
	Description string              `json:"description,omitempty"`
	Interfaces  []VirtualInterfaceDTO `json:"interfaces"`
	CreatedAt   time.Time           `json:"created_at,omitempty"`
	UpdatedAt   time.Time           `json:"updated_at,omitempty"`
}

type CreateVirtualNeRequest struct {
	Element VirtualNetworkElementDTO `json:"element"`
}

type UpdateVirtualNeRequest struct {
	Element VirtualNetworkElementDTO `json:"element"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func (dto *VirtualNetworkElementDTO) ToProto() (*pb.VirtualNetworkElement, error) {
	element := &pb.VirtualNetworkElement{
		Name:        dto.Name,
		IpAddress:   dto.IPAddress,
		Vendor:      dto.Vendor,
		Model:       dto.Model,
		Type:        dto.Type,
		Description: dto.Description,
	}

	if dto.ID != "" {
		id, err := uuid.Parse(dto.ID)
		if err != nil {
			return nil, err
		}
		element.Id = id.String()
	}

	if dto.GroupID != "" {
		groupID, err := uuid.Parse(dto.GroupID)
		if err != nil {
			return nil, err
		}
		element.GroupId = groupID.String()
	}

	interfaces := make([]*pb.VirtualInterface, 0, len(dto.Interfaces))
	for _, iface := range dto.Interfaces {
		protoIface := &pb.VirtualInterface{
			Name:          iface.Name,
			Type:          iface.Type,
			BandwidthMbps: iface.BandwidthMbps,
			Mtu:           iface.MTU,
			Mac:           iface.MAC,
			Description:   iface.Description,
		}
		if iface.ID != "" {
			protoIface.Id = iface.ID
		}
		interfaces = append(interfaces, protoIface)
	}
	element.Interfaces = interfaces

	return element, nil
}

func FromProto(element *pb.VirtualNetworkElement) *VirtualNetworkElementDTO {
	if element == nil {
		return nil
	}

	dto := &VirtualNetworkElementDTO{
		ID:          element.GetId(),
		GroupID:     element.GetGroupId(),
		Name:        element.GetName(),
		IPAddress:   element.GetIpAddress(),
		Vendor:      element.GetVendor(),
		Model:       element.GetModel(),
		Type:        element.GetType(),
		Description: element.GetDescription(),
	}

	if element.GetCreatedAt() != nil {
		dto.CreatedAt = element.GetCreatedAt().AsTime()
	}
	if element.GetUpdatedAt() != nil {
		dto.UpdatedAt = element.GetUpdatedAt().AsTime()
	}

	interfaces := make([]VirtualInterfaceDTO, 0, len(element.GetInterfaces()))
	for _, iface := range element.GetInterfaces() {
		interfaces = append(interfaces, VirtualInterfaceDTO{
			ID:            iface.GetId(),
			Name:          iface.GetName(),
			Type:          iface.GetType(),
			BandwidthMbps: iface.GetBandwidthMbps(),
			MTU:           iface.GetMtu(),
			MAC:           iface.GetMac(),
			Description:   iface.GetDescription(),
		})
	}
	dto.Interfaces = interfaces

	return dto
}

