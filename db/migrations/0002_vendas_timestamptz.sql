-- Migration 0002: altera vendas.criado_em para TIMESTAMPTZ (PostgreSQL), convertendo os valores existentes como UTC.
-- A engine é PostgreSQL, escolha do humano.
-- Reversão manual: ALTER TABLE vendas ALTER COLUMN criado_em TYPE TIMESTAMP USING criado_em AT TIME ZONE 'UTC';

ALTER TABLE vendas ALTER COLUMN criado_em TYPE TIMESTAMPTZ USING criado_em AT TIME ZONE 'UTC';
