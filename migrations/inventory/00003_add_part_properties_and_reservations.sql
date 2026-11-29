-- +goose Up
ALTER TABLE parts
    ADD COLUMN IF NOT EXISTS reserved INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS properties JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE parts DROP CONSTRAINT IF EXISTS parts_reserved_check;
ALTER TABLE parts ADD CONSTRAINT parts_reserved_check
    CHECK (reserved >= 0 AND reserved <= stock_quantity);

UPDATE parts SET properties = '{"hull":{"strength":50}}'::jsonb WHERE uuid = '550e8400-e29b-41d4-a716-446655440001';
UPDATE parts SET properties = '{"hull":{"strength":100}}'::jsonb WHERE uuid IN ('550e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440007');
UPDATE parts SET properties = '{"engine":{"class":"C","required_strength":30}}'::jsonb WHERE uuid = '550e8400-e29b-41d4-a716-446655440003';
UPDATE parts SET properties = '{"engine":{"class":"B","required_strength":60}}'::jsonb WHERE uuid = '550e8400-e29b-41d4-a716-446655440004';
UPDATE parts SET properties = '{"shield":{"shield_type":"energy"}}'::jsonb WHERE uuid = '550e8400-e29b-41d4-a716-446655440005';
UPDATE parts SET properties = '{"weapon":{"weapon_type":"laser"}}'::jsonb WHERE uuid = '550e8400-e29b-41d4-a716-446655440006';

-- +goose Down
ALTER TABLE parts DROP CONSTRAINT IF EXISTS parts_reserved_check;
ALTER TABLE parts DROP COLUMN IF EXISTS properties;
ALTER TABLE parts DROP COLUMN IF EXISTS reserved;
