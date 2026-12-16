# ARA 848 · Restauração de Fotos

![demo](assets/demo.gif)

![logo](assets/logo.svg)

**Fotos antigas recuperadas com método — e o original nunca é tocado.**

O ARA 848 é um agente local e privado de restauração de fotos. Você descreve
a foto e os danos dela (risco, mancha, dobra, rasgo, mofo, desbotado, poeira
— com gravidade, área afetada e posição) e ele devolve a análise completa:
área afetada, gravidade média, **nota de recuperabilidade**, plano de
restauração em etapas ordenadas com tempo estimado e risco de cada uma,
avisos de conservação e um **antes/depois em SVG** com os danos desenhados
onde você declarou. Go, só biblioteca padrão, zero dependências.

## O que ele faz

- **Análise de dano**: 7 tipos reconhecidos, cada um com técnica indicada
  (inpainting, reconstrução por simetria, limpeza seca para mofo…) e custo
  de tempo por cm² afetado.
- **Plano em ordem segura**: isolamento se houver mofo → digitalização de
  preservação a 600 dpi → cópia de trabalho → recuperação de tom → danos da
  maior área para a menor → nitidez/grão → arquivamento.
- **Recuperabilidade 0–100** a partir de área × gravidade, desbotamento e
  perda de contraste, com veredito em linguagem clara.
- **Avisos honestos**: mofo faz mal à saúde, parte reconstruída é inferência
  (anote na ficha!), emulsão pré-1950 é frágil.

## Exemplo (saída real da demo)

```text
$ ./bin/ara848 demo
ARA 848 · Restauração de Fotos — Família no quintal da casa da vó (1962)
12.7×8.9 cm · desbotado 38% · contraste restante 62%
danos: 7 (área afetada 18.5%, gravidade média 2.57)
  desbotado  ×1
  dobra      ×1
  mancha     ×1
  mofo       ×1
  poeira     ×1
  risco      ×2

recuperabilidade: 74.5/100 — recuperação muito boa — dano tratável sem inventar conteúdo
tempo total estimado: 105 min

plano de restauração:
 1. Isolamento e limpeza seca (20 min, risco alto (saúde))
    máscara, luvas e pincel macio longe de outras fotos; mofo ativo contamina o acervo
 2. Digitalização de preservação (10 min, risco baixo)
    scan a 600 dpi (3000×2102 px) em TIFF, sem correções automáticas — este é o master intocável
 3. Cópia de trabalho (2 min, risco baixo)
    toda restauração acontece numa cópia; o master nunca é editado
 4. Recuperação de tom (26 min, risco baixo)
    ponto preto/branco e reequilíbrio de canais (desbotado 38%, contraste restante 62%)
 5. Manchas (água/café/foxing) (13 min, risco médio)
    1 ocorrência(s), 6.0% da foto — correção local de cor + reconstrução de textura
 ...
```

![print da mesa do restaurador](assets/print.png)

![gráfico de danos](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. Sem dependências: nada é baixado.

```sh
./bin/ara848 demo                                        # ficha da foto de 1962
./bin/ara848 restaurar exemplo/foto-demo.json --svg antes-depois.svg
./bin/ara848 grafico assets/grafico.svg                  # determinístico
./bin/ara848 serve                                       # http://127.0.0.1:8480
make test                                                # testes
make check                                               # testes + gráfico byte a byte
```

O JSON da foto aceita `titulo`, `ano`, `largura_cm`, `altura_cm`,
`desbotado_pct`, `contraste_pct` e `danos[]` com `tipo`, `gravidade` (1–5),
`area_pct`, `x` e `y` (0–1). Veja `exemplo/foto-demo.json`.

## Interface web — mesa do restaurador

`./bin/ara848 serve` sobe a mesa em `127.0.0.1:8480`: a foto antiga em
moldura de papel com legenda manuscrita, **lupa que segue o mouse**, corte
antes/depois deslizante sobre a própria foto, ficha de conservação em papel
pautado com a nota e o plano, pincéis e frascos ao lado.

## API local

| Rota | Método | O que devolve |
|---|---|---|
| `/api/health` | GET | `{"ok":true,"agente":"ara848","porta":8480,...}` |
| `/api/demo` | GET | foto da demo + análise + SVG antes/depois |
| `/api/restaurar` | POST | corpo = JSON da foto → mesmo formato |

## Testes

```sh
go test ./... -count=1
```

11 testes cobrindo a demo fixa, ordem do plano (mofo primeiro, arquivamento
por último), foto íntegra vs. dano grave, validação do JSON, determinismo do
antes/depois e do gráfico e as rotas do servidor.

## Privacidade

Tudo roda na sua máquina: o servidor escuta só em `127.0.0.1:8480`, sem rede
externa, sem CDN, sem telemetria e sem dependências. Suas fotos de família
não vão para nuvem nenhuma.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
