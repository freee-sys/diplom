package repository

import (
    "context"
    "errors"
    "strings"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"

    "bnet/core/internal/domain"
)

var ErrNotFound = errors.New("virtual ne: not found")

type PostgresVirtualNeRepository struct {
    pool *pgxpool.Pool
}

func NewPostgresVirtualNeRepository(pool *pgxpool.Pool) *PostgresVirtualNeRepository {
    return &PostgresVirtualNeRepository{pool: pool}
}

func (r *PostgresVirtualNeRepository) Create(ctx context.Context, ne *domain.VirtualNetworkElement) error {
    tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    if _, err = tx.Exec(ctx, `
        INSERT INTO network_elements (
            id, group_id, name, ip_address, vendor, model, type, description, is_virtual, created_at, updated_at
        ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,TRUE,$9,$10)
    `,
        ne.ID,
        uuidOrNull(ne.GroupID),
        ne.Name,
        nullIfEmpty(ne.IPAddress),
        nullIfEmpty(ne.Vendor),
        nullIfEmpty(ne.Model),
        ne.Type,
        nullIfEmpty(ne.Description),
        ne.CreatedAt,
        ne.UpdatedAt,
    ); err != nil {
        return err
    }

    for _, iface := range ne.Interfaces {
        if _, err = tx.Exec(ctx, `
            INSERT INTO network_element_interfaces (
                id, element_id, name, interface_type, bandwidth_mbps, mtu, mac, description, created_at, updated_at
            ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
        `,
            iface.ID,
            ne.ID,
            iface.Name,
            iface.Type,
            nullIfZero(iface.BandwidthMbps),
            nullIfZero(int64(iface.MTU)),
            nullIfEmpty(iface.MAC),
            nullIfEmpty(iface.Description),
            iface.CreatedAt,
            iface.UpdatedAt,
        ); err != nil {
            return err
        }
    }

    if err = tx.Commit(ctx); err != nil {
        return err
    }
    return nil
}

func (r *PostgresVirtualNeRepository) Update(ctx context.Context, ne *domain.VirtualNetworkElement) error {
    tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback(ctx)
    }()

    cmdTag, err := tx.Exec(ctx, `
        UPDATE network_elements SET
            group_id = $2,
            name = $3,
            ip_address = $4,
            vendor = $5,
            model = $6,
            type = $7,
            description = $8,
            updated_at = $9
        WHERE id = $1 AND is_virtual = TRUE
    `,
        ne.ID,
        uuidOrNull(ne.GroupID),
        ne.Name,
        nullIfEmpty(ne.IPAddress),
        nullIfEmpty(ne.Vendor),
        nullIfEmpty(ne.Model),
        ne.Type,
        nullIfEmpty(ne.Description),
        ne.UpdatedAt,
    )
    if err != nil {
        return err
    }
    if cmdTag.RowsAffected() == 0 {
        return ErrNotFound
    }

    if _, err = tx.Exec(ctx, `DELETE FROM network_element_interfaces WHERE element_id = $1`, ne.ID); err != nil {
        return err
    }

    for _, iface := range ne.Interfaces {
        if _, err = tx.Exec(ctx, `
            INSERT INTO network_element_interfaces (
                id, element_id, name, interface_type, bandwidth_mbps, mtu, mac, description, created_at, updated_at
            ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
        `,
            iface.ID,
            ne.ID,
            iface.Name,
            iface.Type,
            nullIfZero(iface.BandwidthMbps),
            nullIfZero(int64(iface.MTU)),
            nullIfEmpty(iface.MAC),
            nullIfEmpty(iface.Description),
            iface.CreatedAt,
            iface.UpdatedAt,
        ); err != nil {
            return err
        }
    }

    if err = tx.Commit(ctx); err != nil {
        return err
    }
    return nil
}

func (r *PostgresVirtualNeRepository) Delete(ctx context.Context, id uuid.UUID) error {
    cmdTag, err := r.pool.Exec(ctx, `DELETE FROM network_elements WHERE id = $1 AND is_virtual = TRUE`, id)
    if err != nil {
        return err
    }
    if cmdTag.RowsAffected() == 0 {
        return ErrNotFound
    }
    return nil
}

func (r *PostgresVirtualNeRepository) Get(ctx context.Context, id uuid.UUID) (*domain.VirtualNetworkElement, error) {
    row := r.pool.QueryRow(ctx, `
        SELECT id, group_id, name, COALESCE(ip_address::text,''), COALESCE(vendor,''), COALESCE(model,''), type, COALESCE(description,''), created_at, updated_at
        FROM network_elements WHERE id = $1 AND is_virtual = TRUE
    `, id)

    var (
        ne domain.VirtualNetworkElement
        groupID uuid.UUID
    )

    if err := row.Scan(
        &ne.ID,
        &groupID,
        &ne.Name,
        &ne.IPAddress,
        &ne.Vendor,
        &ne.Model,
        &ne.Type,
        &ne.Description,
        &ne.CreatedAt,
        &ne.UpdatedAt,
    ); err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, ErrNotFound
        }
        return nil, err
    }
    if groupID != uuid.Nil {
        ne.GroupID = groupID
    }

    rows, err := r.pool.Query(ctx, `
        SELECT id, name, interface_type, bandwidth_mbps, mtu, mac, description, created_at, updated_at
        FROM network_element_interfaces WHERE element_id = $1
    `, id)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    for rows.Next() {
        var iface domain.VirtualInterface
        var bandwidth *float64
        var mtu *int64
        var mac *string
        var description *string

        if err := rows.Scan(
            &iface.ID,
            &iface.Name,
            &iface.Type,
            &bandwidth,
            &mtu,
            &mac,
            &description,
            &iface.CreatedAt,
            &iface.UpdatedAt,
        ); err != nil {
            return nil, err
        }
        if bandwidth != nil {
            iface.BandwidthMbps = *bandwidth
        }
        if mtu != nil {
            iface.MTU = uint32(*mtu)
        }
        if mac != nil {
            iface.MAC = *mac
        }
        if description != nil {
            iface.Description = *description
        }
        ne.Interfaces = append(ne.Interfaces, iface)
    }
    if rows.Err() != nil {
        return nil, rows.Err()
    }

    return &ne, nil
}

func uuidOrNull(id uuid.UUID) any {
    if id == uuid.Nil {
        return nil
    }
    return id
}

func nullIfEmpty(value string) any {
    if strings.TrimSpace(value) == "" {
        return nil
    }
    return value
}

func nullIfZero(value any) any {
    switch v := value.(type) {
    case float64:
        if v == 0 {
            return nil
        }
        return v
    case int64:
        if v == 0 {
            return nil
        }
        return v
    default:
        return value
    }
}
