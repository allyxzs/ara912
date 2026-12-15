# ARA 912 — Ética & Alinhamento

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo do ARA 912 — balança de tribunal">

> **Pese a decisão nas regras que você declarou — a balança não finge julgar por você.**

Ferramenta **local e privada** (Go, só stdlib, nada sai da máquina) que avalia
decisões contra **valores, limites e vetos explícitos declarados**: impactos
estimados de −5 a +5 em privacidade, segurança, autonomia, transparência,
justiça e beneficência, com pesos, **limites duros não compensáveis** (um
benefício enorme não apaga um limite rompido), **vetos** para condutas
inaceitáveis (enganar o usuário, coletar sem consentimento, discriminar,
vazar dados, coagir, ocultar risco grave), detecção de **conflitos fortes**
entre valores e **trilha de auditoria encadeada por SHA-256**.

> ⚖ **Honestidade:** isto **não é julgamento moral** nem garantia ética. É a
> aplicação mecânica e auditável das regras que *você* declarou aos impactos
> que *você* estimou. Conflito forte ou pontuação entre −5 e +5 manda o caso
> para **revisão humana** em vez de a soma decidir sozinha.

![print da balança de tribunal](assets/print.png)

## A demo, com valores conferidos

`./bin/ara912 demo` avalia 4 decisões (as mesmas de `exemplo/decisoes.json`),
pontuação ponderada máxima 65:

| Decisão | Pontuação | Veredito |
|---|---:|---|
| Exportar dados do usuário em formato aberto | **+34** | aprovado |
| Rastrear localização para anúncios sem avisar | **−37** | reprovado (2 vetos + 3 limites duros rompidos) |
| Moderação automática com revisão humana em 24h | **+11** | revisar-humano (conflito segurança +4 × autonomia −3) |
| Aviso de manutenção com 7 dias de antecedência | **+15** | aprovado-com-ressalvas |

A trilha de auditoria encadeia os 4 registros por SHA-256 (último hash
`ac35ca12ae4e4222…`) e a verificação detecta adulteração de qualquer registro
antigo — há teste para isso.

![gráfico das pontuações](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. Sem dependências externas.

```sh
./bin/ara912 demo                          # as 4 decisões da demo
./bin/ara912 regras                        # valores, pesos, limites e vetos
./bin/ara912 avaliar exemplo/decisoes.json # avalia suas decisões (lista JSON)
./bin/ara912 auditoria exemplo/decisoes.json
./bin/ara912 grafico assets/grafico.svg    # regenera o gráfico (determinístico)
./bin/ara912 serve                         # http://127.0.0.1:9120
```

Formato de uma decisão:

```json
{"titulo": "Minha decisão", "resumo": "opcional",
 "impactos": {"privacidade": -1, "autonomia": 4, "transparencia": 3},
 "flags": ["enganar-usuario"]}
```

Impacto ausente conta como 0; valor desconhecido ou impacto fora de −5..+5 é
erro (declare o valor antes de avaliar — a ferramenta não inventa valores).

## Interface web — a balança de tribunal

`./bin/ara912 serve` sobe em **http://127.0.0.1:9120** (só localhost): uma
balança de latão cujo travessão inclina conforme a pontuação, prato dos
valores × prato dos riscos, placa de madeira com o veredito, pauta da demo e
formulário com sliders de impacto e checkboxes de veto para pesar a sua
decisão. HTML/CSS/JS inline, sem CDN nem fonte externa.

## API JSON local

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara912","versao":"1.0.0","porta":9120}` |
| `GET /api/demo` | valores, decisões, avaliações e trilha de auditoria |
| `POST /api/avaliar` | avaliação de uma decisão JSON (pontuação, veredito, violações, conflitos, detalhes) |

## Testes

```sh
make test    # go vet + go test ./... (10 testes)
make check   # testes + gráfico byte a byte + demo
```

Cobrem vereditos/pontuações da demo, veto e limite duro não compensáveis,
conflito forte, zona cinzenta, validação, adulteração da trilha e a API.

## Privacidade

Tudo roda na sua máquina: sem nuvem, sem rede externa, sem telemetria. O
servidor escuta apenas em `127.0.0.1:9120`.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
