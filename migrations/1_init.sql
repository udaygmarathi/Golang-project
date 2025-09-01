-- Optional reference migration (GORM auto-migrates on boot)
CREATE TABLE IF NOT EXISTS orders (
  order_id varchar(40) PRIMARY KEY,
  customer_name text NOT NULL,
  address text NOT NULL,
  item text NOT NULL,
  size text NOT NULL,
  status varchar(32) NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS order_events (
  id bigserial PRIMARY KEY,
  order_id varchar(40) NOT NULL REFERENCES orders(order_id),
  event text NOT NULL,
  timestamp timestamptz NOT NULL DEFAULT now(),
  meta jsonb
);

CREATE INDEX IF NOT EXISTS idx_order_events_order_id ON order_events(order_id);
CREATE INDEX IF NOT EXISTS idx_order_events_timestamp ON order_events(timestamp);
