-- Initial schema for equipment tracking MVP.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS employees (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  full_name text NOT NULL,
  email text UNIQUE,
  department text,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS equipment (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  inventory_number text NOT NULL UNIQUE,
  name text NOT NULL,
  category text,
  status text NOT NULL CHECK (status IN ('in_stock', 'assigned', 'written_off')),
  serial_number text,
  notes text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS assignment_events (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  equipment_id uuid NOT NULL REFERENCES equipment(id) ON DELETE CASCADE,
  employee_id uuid REFERENCES employees(id) ON DELETE RESTRICT,
  event_type text NOT NULL CHECK (event_type IN ('assign', 'return', 'write_off')),
  occurred_at timestamptz NOT NULL DEFAULT now(),
  performed_by text NOT NULL,
  comment text,
  -- Business constraints for MVP:
  -- assign -> employee_id required
  -- return/write_off -> employee_id must be null (storage of "who returned" not needed for MVP)
  CHECK (
    (event_type = 'assign' AND employee_id IS NOT NULL)
    OR
    ((event_type = 'return' OR event_type = 'write_off') AND employee_id IS NULL)
  )
);

CREATE INDEX IF NOT EXISTS idx_assignment_events_equipment_occurred_at
  ON assignment_events (equipment_id, occurred_at DESC, id DESC);

