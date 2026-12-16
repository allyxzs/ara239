# ARA 239 · Rádio Comunitária

![Demo do ARA 239](assets/demo.gif)

<img src="assets/logo.svg" width="96" align="right" alt="Logo do ARA 239">

**Programação, locução e participação local: a grade do dia sob
controle, sem sair do estúdio — nem da sua máquina.**

O ARA 239 organiza a rádio comunitária: monta a grade ordenada, diz o
que está **no ar** e o que vem depois, detecta **conflitos** (programas
sobrepostos) e **buracos** (horários sem programa), soma os minutos de
cada locutor e modera a fila de recados dos ouvintes — telefone
mascarado, link e ofensa sinalizados antes de qualquer leitura no ar.
Ele **não transmite nem envia nada**: a emissora, o streaming e a
leitura dos recados são seus.

> **Ressalva honesta:** confira a outorga/licença da emissora
> comunitária e os direitos das músicas tocadas. Recado de ouvinte só
> vai ao ar com moderação — o agente sinaliza, quem decide é o locutor.

## Exemplo (demo fictícia, saída real)

```console
$ ./bin/ara239 demo
Rádio Voz do Bairro FM 87,9 (fictícia) · agora 10:20
No ar: Manhã de Música · Próximo: Almoço com Viola às 11:30
Grade:
  · 06:00–08:00 Bom Dia, Bairro (Dona Cida, 120 min · participação do ouvinte) [encerrado]
  · 08:00–09:00 Jornal da Manhã (Rafael Prado, 60 min) [encerrado]
  ● 09:00–11:00 Manhã de Música (Lúcia Mendes, 120 min · participação do ouvinte) [no ar]
  · 11:30–13:00 Almoço com Viola (Seu Zé, 90 min · participação do ouvinte) [a seguir]
  · 13:00–15:00 Tarde Jovem (Bia Santos, 120 min · participação do ouvinte) [a seguir]
  · 15:00–16:00 Esporte Local (Rafael Prado, 60 min · participação do ouvinte) [a seguir]
  · 19:00–21:00 Noite de Seresta (Dona Cida, 120 min) [a seguir]
Conflitos: nenhum
Buracos na grade:
  ○ 11:00–11:30 sem programa (30 min) — vinheta, reprise ou novo programa
  ○ 16:00–19:00 sem programa (180 min) — vinheta, reprise ou novo programa
Horas de programação: 11.5 h
Minutos por locutor: Dona Cida 240 · Bia Santos 120 · Lúcia Mendes 120 · Rafael Prado 120 · Seu Zé 90
Recados dos ouvintes (moderados):
  [liberado] Maria do Jardim Aurora: Manda um abraço para a turma da feira de domingo!
  [segurar: contém contato/segredo — mascarado na exibição] Ouvinte anonimo: Meu telefone é •••21, me liga para o sorteio
  [segurar: contém link — conferir antes de ler no ar] Carlos: Acesse www.exemplo-spam.com e ganhe prêmio
  [liberado] Ana Paula: Pedido de música: toca aquela moda antiga do almoço com viola, por favor.
```

![Print da interface](assets/print.png)

![Gráfico da grade do dia](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```console
./bin/ara239 demo                              # grade fictícia analisada
./bin/ara239 analisar exemplo/grade-exemplo.json
./bin/ara239 grafico assets/grafico.svg        # gráfico SVG determinístico
./bin/ara239 serve                             # http://127.0.0.1:2390
make check                                     # testes + gráfico byte a byte
```

O JSON de entrada tem `emissora`, `agora` (`HH:MM`), `programas`
(lista de `{nome, locutor, inicio, fim, participacao}`) e `recados`
(lista de `{ouvinte, texto}`) — veja `exemplo/grade-exemplo.json`.

## Interface

Vinho e preto com âmbar: placa **NO AR** pulsante, relógio de estúdio
gigante, grade do dia com o programa atual destacado e a fila de
recados já moderada ao lado. Dá para colar o JSON de outra grade e
analisar na hora, sem sair da máquina.

## API local

| Rota | O que faz |
| --- | --- |
| `GET /api/health` | `{"ok": true, "agente": "ara239", "porta": 2390}` |
| `GET /api/demo` | análise completa da grade fictícia |
| `POST /api/analisar` | analisa o JSON enviado e devolve o resultado |

## Testes

```console
go test ./... -count=1
```

Cobrem no-ar/próximo, conflitos, buracos, horários inválidos, minutos
por locutor, moderação de recados, mascaramento, gráfico
determinístico e o servidor (health/demo/POST/página).

## Privacidade

Local e privado: servidor só em `127.0.0.1:2390`, sem rede externa,
sem CDN, sem telemetria. Emissora, programas e recados da demo são
fictícios; contatos e segredos na entrada são mascarados na saída.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
