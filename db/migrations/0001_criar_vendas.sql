-- Migration 0001: cria a tabela vendas com índice em criado_em.
-- criado_em guarda o horário em UTC; quem preenche é a aplicação.
-- Reversão manual: DROP INDEX ix_vendas_criado_em; DROP TABLE vendas;

CREATE TABLE vendas (
    id BIGINT NOT NULL,
    produto VARCHAR(255) NOT NULL,
    valor DECIMAL(12,2) NOT NULL,
    criado_em TIMESTAMP NOT NULL,
    CONSTRAINT pk_vendas PRIMARY KEY (id)
);

CREATE INDEX ix_vendas_criado_em ON vendas (criado_em);
