CREATE TABLE IF NOT EXISTS network_elements (
    id UUID PRIMARY KEY,
    group_id UUID NULL,
    name TEXT NOT NULL,
    ip_address INET NULL,
    vendor TEXT NULL,
    model TEXT NULL,
    type TEXT NOT NULL,
    description TEXT NULL,
    is_virtual BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS network_element_interfaces (
    id UUID PRIMARY KEY,
    element_id UUID NOT NULL REFERENCES network_elements(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    interface_type TEXT NOT NULL,
    bandwidth_mbps NUMERIC(18,4) NULL,
    mtu INTEGER NULL,
    mac MACADDR NULL,
    description TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_network_elements_is_virtual ON network_elements(is_virtual);
CREATE INDEX IF NOT EXISTS idx_ne_ifaces_element_id ON network_element_interfaces(element_id);
