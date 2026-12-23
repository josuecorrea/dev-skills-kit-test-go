package calc

import (
	"os"
	"strings"
	"testing"
)

const caminhoMigrationVendas = "db/migrations/0001_criar_vendas.sql"

func lerMigrationVendas(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(caminhoMigrationVendas)
	if err != nil {
		t.Fatalf("não foi possível ler %s: %v", caminhoMigrationVendas, err)
	}
	return string(b)
}

func normalizarSQL(s string) string {
	s = strings.Join(strings.Fields(strings.ToLower(s)), " ")
	s = strings.ReplaceAll(s, " (", "(")
	s = strings.ReplaceAll(s, "( ", "(")
	s = strings.ReplaceAll(s, " )", ")")
	return s
}

func contemSQL(conteudo, trecho string) bool {
	return strings.Contains(normalizarSQL(conteudo), normalizarSQL(trecho))
}

func TestMigrationVendasCriaTabela(t *testing.T) {
	conteudo := lerMigrationVendas(t)
	trechos := []string{
		"create table vendas",
		"id bigint not null",
		"produto varchar(255) not null",
		"valor decimal(12,2) not null",
		"criado_em timestamp not null",
	}
	for _, trecho := range trechos {
		if !contemSQL(conteudo, trecho) {
			t.Fatalf("migration deveria conter %q", trecho)
		}
	}
}

func TestMigrationVendasTemChavePrimaria(t *testing.T) {
	if !contemSQL(lerMigrationVendas(t), "primary key(id)") {
		t.Fatal("migration deveria declarar id como chave primária")
	}
}

func TestMigrationVendasTemIndiceCriadoEm(t *testing.T) {
	if !contemSQL(lerMigrationVendas(t), "create index ix_vendas_criado_em on vendas(criado_em)") {
		t.Fatal("migration deveria criar o índice ix_vendas_criado_em")
	}
}

func TestContemSQLSemIndice(t *testing.T) {
	sql := "CREATE TABLE vendas (id BIGINT NOT NULL);"
	if contemSQL(sql, "create index ix_vendas_criado_em on vendas(criado_em)") {
		t.Fatal("contemSQL deveria acusar ausência do índice")
	}
}

const caminhoMigrationVendasTimestamptz = "db/migrations/0002_vendas_timestamptz.sql"

const sqlAlteraCriadoEmTimestamptz = "alter table vendas alter column criado_em type timestamptz using criado_em at time zone 'utc'"

func lerMigration(t *testing.T, caminho string) string {
	t.Helper()
	b, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatalf("não foi possível ler %s: %v", caminho, err)
	}
	return string(b)
}

func TestMigrationVendasTimestamptzExiste(t *testing.T) {
	if strings.TrimSpace(lerMigration(t, caminhoMigrationVendasTimestamptz)) == "" {
		t.Fatal("migration 0002 não deveria estar vazia")
	}
}

func TestMigrationVendasTimestamptzAlteraCriadoEm(t *testing.T) {
	if !contemSQL(lerMigration(t, caminhoMigrationVendasTimestamptz), sqlAlteraCriadoEmTimestamptz) {
		t.Fatal("migration 0002 deveria alterar criado_em para TIMESTAMPTZ tratando o valor como UTC")
	}
}

func TestMigrationVendasTimestamptzNaoRemoveDados(t *testing.T) {
	conteudo := normalizarSQL(lerMigration(t, caminhoMigrationVendasTimestamptz))
	for _, proibido := range []string{"drop table", "drop column"} {
		if strings.Contains(conteudo, proibido) {
			t.Fatalf("migration 0002 não deveria conter %q", proibido)
		}
	}
}

func TestContemSQLSemTimestamptz(t *testing.T) {
	sql := "ALTER TABLE vendas ALTER COLUMN criado_em TYPE TIMESTAMP USING criado_em AT TIME ZONE 'UTC';"
	if contemSQL(sql, sqlAlteraCriadoEmTimestamptz) {
		t.Fatal("contemSQL deveria acusar ausência de TIMESTAMPTZ")
	}
}

func TestContemSQLIgnoraFormatacao(t *testing.T) {
	sql := "CREATE   INDEX ix_vendas_criado_em\n  ON vendas ( criado_em )"
	if !contemSQL(sql, "create index ix_vendas_criado_em on vendas(criado_em)") {
		t.Fatal("contemSQL deveria ignorar caixa e quebras de linha")
	}
}
