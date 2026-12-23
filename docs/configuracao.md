# Configuração

Variáveis de ambiente usadas pelo pacote `calc`. Nunca registre valores reais aqui.

## CALC_API_KEY
- **Para que serve**: chave de API lida por `calc.ChaveAPI()`.
- **Obrigatória**: sim, para quem chama `ChaveAPI`. Ausente ou vazia gera `ErrChaveAPIAusente`.
- **Onde é definida**: ainda não definido. HUMANO: decidir o local por ambiente (ver [decisões](decisoes/2026-12-22-adicionar-chaveapi-lendo-calc-api-key-do-ambiente.md)).
- **Exemplo de formato**: `CALC_API_KEY=<sua-chave-aqui>`
