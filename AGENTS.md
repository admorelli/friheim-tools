# Claude Code - Diretrizes do Projeto

Este arquivo contém as diretrizes que devem ser seguidas ao trabalhar com Claude Code neste projeto.

## 🎯 Visão Geral do Projeto

**Objetivo:** Criar um ecossistema moderno de ferramentas para a comunidade de servidores privados de Ragnarok Online, substituindo ferramentas antigas, Windows-only e muitas vezes infectadas com vírus.

**Estratégia:**
1. **ro-toolkit** - Biblioteca Go + CLI para manipular arquivos de recursos do RO (.grf, .spr, .act, etc.)
2. **Aplicações GUI separadas** - GRF Editor, NPC Editor v2, etc. em repositórios próprios que importam ro-toolkit
3. **Moderno, cross-platform, limpo** - Funciona em Windows/Linux/macOS, código bem organizado, zero dependências externas

## ⚠️ Diretrizes Importantes

### Geração de Arquivos

**IMPORTANTE**: NÃO gere arquivos `.md` (markdown) automaticamente sem que seja explicitamente solicitado.

- ❌ Nunca crie documentação, READMEs ou arquivos de especificação sem pedido explícito
- ✅ Sempre pergunte antes de criar novos arquivos de documentação
- ✅ Apenas adicione código, testes e arquivos de implementação quando solicitado

### Uso de Recursos

**IMPORTANTE**: NÃO use ferramentas ou recursos que vão consumir limites desnecessariamente.

- ❌ Evite usar WebSearch ou WebFetch sem necessidade real
- ❌ Não faça buscas especulativas ou "por garantia"
- ✅ Use apenas quando for essencial para completar a tarefa
- ✅ Prefira consultar documentação local quando disponível

### Ferramentas e Buscas

- ❌ Não use o Agent tool para buscas simples que podem ser feitas com Grep/Glob
- ❌ Não faça múltiplas buscas paralelas "especulativas"
- ✅ Use Grep/Glob para buscas diretas de código
- ✅ Use Read para ler arquivos conhecidos
- ✅ Seja cirúrgico e direto nas buscas

### Comunicação

- ✅ Seja conciso e direto nas respostas
- ✅ Evite preambles desnecessários ("Aqui está...", "Vou fazer...")
- ✅ Foque no resultado, não no processo
- ❌ Não adicione resumos ou explicações não solicitadas

### Git e Commits

**IMPORTANTE**: Sobre commits e autoria:

- ✅ Use SEMPRE o usuário configurado no repositório local ou global do git
- ❌ NUNCA adicione `Co-Authored-By: Claude <noreply@anthropic.com>`
- ❌ NUNCA adicione assinaturas ou co-autoria do Claude
- ❌ NUNCA adicione "Generated with Claude Code" ou similares
- ✅ Commits devem ter apenas o autor humano configurado no git
- ✅ Mensagens de commit devem ser diretas e descritivas

## 📂 Estrutura de Documentação

### Onde Encontrar Informações

- **[STATUS.md](STATUS.md)** - Status atual do projeto, features implementadas e pendentes
- **[ARCHITECTURE.md](ARCHITECTURE.md)** - Decisões arquiteturais e estrutura do projeto
- **[DEVELOPMENT.md](DEVELOPMENT.md)** - Notas técnicas, comandos úteis, padrões de código
- **[docs/formats/](docs/formats/)** - Especificações detalhadas dos formatos de arquivo RO
- **[README.md](README.md)** - Visão geral e quick start do projeto
- **[CONTRIBUTING.md](CONTRIBUTING.md)** - Guia para contribuidores

### Quando Atualizar Documentação

- **STATUS.md**: Quando completar features ou identificar novos problemas
- **ARCHITECTURE.md**: Quando houver mudanças estruturais significativas
- **DEVELOPMENT.md**: Quando descobrir novos padrões ou técnicas úteis
- **Outros**: Apenas quando explicitamente solicitado

## 🎯 Filosofia de Desenvolvimento

1. **Simplicidade** - APIs limpas e mínimas
2. **Performance** - Algoritmos e estruturas eficientes
3. **Segurança** - Validar todos os inputs, tratar todos os erros
4. **Compatibilidade** - Suportar todas as versões de formatos RO
5. **Documentação** - Apenas APIs públicas (via GoDoc)
6. **Testes** - Meta de >80% coverage
7. **Zero Dependências** - Apenas stdlib do Go

## 🛠️ Comandos Rápidos

```bash
make build              # Compilar CLI tools
make test               # Rodar testes
make test-coverage      # Testes com coverage
make lint               # Linter
make fmt                # Formatar código
```

Para mais comandos, consulte [DEVELOPMENT.md](DEVELOPMENT.md).

## 📋 Detalhes do Projeto

- **GitHub**: zhaori96/ro-toolkit
- **Licença**: GPL v3
- **Go Version**: 1.25.1
- **Versão Atual**: v0.0.1
- **Versionamento**: Unificado (biblioteca e CLI juntos)

## 🔗 Links Úteis

- **Código de Referência**: `/home/leonardo/Projects/ro/GRFEditor` (C# implementation)
- **Specs de Formatos**: [docs/formats/](docs/formats/)
- **Arquitetura**: [ARCHITECTURE.md](ARCHITECTURE.md)

---

**Última Atualização**: 2025-10-08
**Para status detalhado do projeto, consulte [STATUS.md](STATUS.md)**

---

## Friheim fork rules (admorelli/friheim-tools)

Everything above is the upstream ro-toolkit guide (in Portuguese) and stays
in force — including: do not create documentation files unprompted, zero
external dependencies (Go stdlib only), no AI co-authorship in commits. This
section adds the rules of the Friheim fork. Friheim is a free, no-pay-to-win
Ragnarok Online Renewal server family (Pure 1–5x, Swift 6–20x, Storm
50–100x; first server: Midgard Pure; PACKETVER 20220406). Component versions
are pinned by the umbrella repo `admorelli/friheim` in `versions.lock.json`;
a tools change ships by bumping that lock, not by floating on branch head.

### Boundaries

- Belongs here: the Go library + CLI tools for RO resource formats
  (GRF/SPR/ACT and friends) — `pkg/` library, `internal/`, `cmd/` tools
  (grf-tool, sprite-tool, grf-create, pal-tool).
- Does not belong here: client/server/launcher code (`friheim-client`,
  `friheim-server`, `friheim-launcher` — note the launcher has its own Rust
  `gruf` archive library; do not merge the two or copy code between them
  without a deliberate, reviewed decision); translation content
  (`friheim-translation`); assets (`friheim-assets`); GUI editors (separate
  repos importing this library, per upstream strategy).
- Official game data is player-supplied and **never committed** — test
  fixtures must be synthetic/minimal format samples, not extracted Gravity
  assets. No secrets in git.

### Layered architecture (mapped to this codebase)

Presentation → BLL → DML, dependencies only downward, no skipping, no cycles:

- **Presentation** — `cmd/*` CLIs: flags, output formatting, exit codes
  only. No format logic in `main`.
- **BLL** — format semantics in `pkg/`/`internal/`: what a GRF/SPR/ACT
  structure means, validation rules, conversion decisions (e.g. sprite →
  PNG). Pure and testable over in-memory data.
- **DML** — byte-level reading/writing, compression/encryption, filesystem
  access: no CLI/UI concerns and no policy decisions. BLL asks DML to
  load/store; DML does not decide what is valid content.

Support tooling (generators, fixture builders, examples) stays separate and
reusable, uncoupled from the CLIs. The library must remain importable
without dragging in CLI code.

### YAGNI over upstream

- Keep the fork diff against ro-toolkit minimal, justified and easy to
  rebase: prefer using the library as-is, config/flags, and Friheim-owned
  `cmd/` tools over editing upstream `pkg/` internals. No speculative
  format support or abstractions beyond a concrete Friheim need.
- Reuse this library from other Friheim tooling instead of copying parsers;
  a shared module/crate only at the second real use. (Go module versioning
  is the reuse mechanism here; Cargo workspace rules apply to the Rust
  repos, not this one.)
- Small readable code; validate all input and handle all errors (upstream
  philosophy) — malformed GRF/SPR/ACT input must error, never panic or
  silently corrupt output. Tests concentrated on BLL/DML with synthetic
  fixtures; keep coverage up. `gofmt`/`go vet` clean (`make check`).
  Small focused commits, human author only.

### Verification

```bash
make build   # CLI tools into bin/
make test    # go test -race -cover ./pkg/...
make check   # fmt + vet + lint + test
```

A format change is verified against synthetic fixtures plus a round-trip
(read → write → read) check; if it affects client data handling, also smoke
test with the Friheim client/launcher flow using player-supplied data
locally — never commit that data. Keep `STATUS.md`/`TODO.md` and the project
`PROGRESS.md` current; on long tasks report status roughly every 5 minutes.
Do not push unless explicitly asked.

### Future work: shared AI harness (APM) — not yet

Planned, not implemented: a shared AI-agent harness for all Friheim repos
via APM (Microsoft Agent Package Manager), proposed repo
`admorelli/friheim-harness` (`.apm/{skills,instructions,agents,prompts,hooks}/`,
`apm.yml` + `apm.lock.yaml` per repo, `apm install --frozen`). Until then
this `AGENTS.md` is the source of truth; do not create that repo or install
APM unless explicitly asked. Tracked in the umbrella `TODO.md`.
