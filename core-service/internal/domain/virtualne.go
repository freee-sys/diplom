package domain

import (
    "errors"
    "net"
    "strings"
    "time"

    "github.com/google/uuid"
)

var (
    ErrInvalidName       = errors.New("virtual ne: invalid name")
    ErrInvalidIPAddress  = errors.New("virtual ne: invalid ip address")
    ErrMissingInterfaces = errors.New("virtual ne: at least one interface required")
)

type VirtualInterface struct {
    ID             uuid.UUID
    Name           string
    Type           string
    BandwidthMbps  float64
    MTU            uint32
    MAC            string
    Description    string
    CreatedAt      time.Time
    UpdatedAt      time.Time
}

type VirtualNetworkElement struct {
    ID          uuid.UUID
    GroupID     uuid.UUID
    Name        string
    IPAddress   string
    Vendor      string
    Model       string
    Type        string
    Description string
    Interfaces  []VirtualInterface
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

func (ne *VirtualNetworkElement) Validate() error {
    if strings.TrimSpace(ne.Name) == "" {
        return ErrInvalidName
    }
    if ne.IPAddress != "" && net.ParseIP(ne.IPAddress) == nil {
        return ErrInvalidIPAddress
    }
    if len(ne.Interfaces) == 0 {
        return ErrMissingInterfaces
    }
    for i := range ne.Interfaces {
        if strings.TrimSpace(ne.Interfaces[i].Name) == "" {
            return errors.New("virtual ne: interface name is required")
        }
    }
    return nil
}

func NewVirtualNetworkElement(ne VirtualNetworkElement) (*VirtualNetworkElement, error) {
    if ne.ID == uuid.Nil {
        ne.ID = uuid.New()
    }
    if ne.CreatedAt.IsZero() {
        ne.CreatedAt = time.Now().UTC()
    }
    ne.UpdatedAt = ne.CreatedAt

    for i := range ne.Interfaces {
        if ne.Interfaces[i].ID == uuid.Nil {
            ne.Interfaces[i].ID = uuid.New()
        }
        if ne.Interfaces[i].CreatedAt.IsZero() {
            ne.Interfaces[i].CreatedAt = ne.CreatedAt
        }
        ne.Interfaces[i].UpdatedAt = ne.Interfaces[i].CreatedAt
    }
    if err := ne.Validate(); err != nil {
        return nil, err
    }
    return &ne, nil
}

func (ne *VirtualNetworkElement) Touch() {
    ne.UpdatedAt = time.Now().UTC()
    for i := range ne.Interfaces {
        ne.Interfaces[i].UpdatedAt = ne.UpdatedAt
    }
}
