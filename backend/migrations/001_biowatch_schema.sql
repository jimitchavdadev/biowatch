CREATE EXTENSION IF NOT EXISTS timescaledb;
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS devices (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  serial_number TEXT UNIQUE NOT NULL,
  name TEXT NOT NULL,
  category TEXT NOT NULL,
  department TEXT NOT NULL,
  criticality TEXT NOT NULL CHECK (criticality IN ('HIGH', 'MEDIUM', 'LOW')),
  status TEXT NOT NULL DEFAULT 'ONLINE' CHECK (status IN ('ONLINE', 'MAINTENANCE', 'DOWN')),
  max_temp_c DOUBLE PRECISION NOT NULL DEFAULT 42.0,
  max_vibration DOUBLE PRECISION NOT NULL DEFAULT 4.5,
  pm_interval_days INT NOT NULL DEFAULT 90,
  last_pm_at TIMESTAMPTZ NOT NULL DEFAULT NOW() - INTERVAL '30 days',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS device_telemetry (
  recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  temperature_c DOUBLE PRECISION NOT NULL,
  vibration_mm_s DOUBLE PRECISION NOT NULL,
  power_watts DOUBLE PRECISION NOT NULL,
  pressure_kpa DOUBLE PRECISION NOT NULL
);

SELECT create_hypertable('device_telemetry', 'recorded_at', if_not_exists => TRUE);

CREATE TABLE IF NOT EXISTS alerts (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  severity TEXT NOT NULL CHECK (severity IN ('WARNING', 'CRITICAL')),
  message TEXT NOT NULL,
  acknowledged BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS work_orders (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  priority TEXT NOT NULL CHECK (priority IN ('HIGH', 'NORMAL')),
  assigned_to TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN', 'IN_PROGRESS', 'COMPLETED')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  completed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS service_history (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  service_type TEXT NOT NULL CHECK (service_type IN ('PREVENTIVE', 'CORRECTIVE', 'CALIBRATION')),
  technician TEXT NOT NULL,
  notes TEXT NOT NULL,
  downtime_minutes INT NOT NULL DEFAULT 0,
  performed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
