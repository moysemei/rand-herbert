# Dicas — Drill 026

**Regra:** antes de abrir uma dica, escreva no código (num comentário) o que você tentou e onde travou. Abra um nível de cada vez. O código do drill 025 só depois do nível 3.

## 1. Negate

<details><summary>Nível 1 — direção</summary>

Coluna "Devolve" da tabela "dois jeitos". Sem `if`.
</details>

<details><summary>Nível 2 — estratégia</summary>

Trocar o sinal é pôr um `-` na frente. Vale para positivo, negativo e zero.
</details>

<details><summary>Nível 3 — quase a resposta</summary>

```
devolver -n
```
</details>

## 2. NegateInPlace

<details><summary>Nível 1 — direção</summary>

Coluna "Escreve no endereço". E a pergunta do problema: você já tem uma função que faz a conta?
</details>

<details><summary>Nível 2 — estratégia</summary>

Desça até o número (`*n`), troque o sinal dele (com o `Negate`, ou com um `-`) e escreva o resultado no mesmo endereço. Sem `return`.
</details>

<details><summary>Nível 3 — quase a resposta</summary>

```
o valor no endereço n = Negate(o valor no endereço n)
```
</details>

## 3. Push

<details><summary>Nível 1 — direção</summary>

O topo é o fim do slice `items`. Que operação de slice põe um item no fim?
</details>

<details><summary>Nível 2 — estratégia</summary>

Acrescente `n` no fim de `s.items` e guarde o resultado **de volta** em `s.items`: o `append` devolve o slice novo, ele não muda o antigo sozinho.
</details>

<details><summary>Nível 3 — quase a resposta</summary>

```
s.items = append(s.items, n)
```
</details>

## 4. Peek

<details><summary>Nível 1 — direção</summary>

Duas perguntas, em ordem: está vazia? Se não, qual é o índice do último item?
</details>

<details><summary>Nível 2 — estratégia</summary>

Guarda primeiro: se `items` não tem nada, devolva `0, false` logo. Senão, o topo é o item no índice `len(items) - 1`: devolva ele com `true`. Não mexa no `items`: `Peek` só olha.
</details>

<details><summary>Nível 3 — quase a resposta</summary>

```
se len(s.items) == 0: devolver 0, false
devolver s.items[len(s.items)-1], true
```
</details>

## 5. Pop

<details><summary>Nível 1 — direção</summary>

O `Pop` é o `Peek` mais um passo. Qual passo? E você já tem um método que faz a primeira parte?
</details>

<details><summary>Nível 2 — estratégia</summary>

Use o `Peek` para pegar o topo e o `ok`. Se não tinha nada, devolva o que ele devolveu. Se tinha, encolha o `items` para a janela que vai do começo até **antes** do último, e devolva o topo que você já guardou. (Sem o `Peek` também dá: a guarda, o último índice, guardar o topo, encolher, devolver.)
</details>

<details><summary>Nível 3 — quase a resposta</summary>

```
top, ok = s.Peek()
se !ok: devolver 0, false
s.items = s.items[:len(s.items)-1]
devolver top, true
```
</details>

## Erros comuns do compilador (e do teste)

| Mensagem | O que significa |
|---|---|
| `cannot use n (variable of type *int) as int value in argument to Negate` | Passou o endereço para quem quer o número. Desça com `*n`. |
| `cannot use Negate(*n) (value of type int) as *int value in assignment` | Escreveu `n = ...`, que troca o endereço. Para escrever no endereço: `*n = ...`. |
| `invalid operation: operator - not defined on n (variable of type *int)` | `-n` com `n` endereço. O sinal vai no número: `-*n`. |
| `too many return values` | `return` com valor numa função sem tipo de retorno. |
| `append(s.items, n) (value of type []int) is not used` | O `append` devolve o slice novo, e ele não foi guardado. Guarde de volta: `s.items = append(...)`. |
| `after Push(10), Push(20), items = [], want [10 20]` | O `Push` mexeu numa cópia (falta o `*` no receiver) ou não guardou o resultado do `append`. |
| `2nd Peek() in a row = 10, true, want 20, true` | O `Peek` tirou o topo. Ele só olha. |
| `2nd Pop() = 20, true, want 10, true` | O `Pop` não encolheu a pilha (ou o receiver está sem `*`). |
| `1st Pop() ... = 10, true, want 20, true` | Tirou do começo. O topo é o fim do slice. |
| `panic: runtime error: index out of range [-1]` | Leu o topo de uma pilha vazia: a guarda vem antes. |
| `missing return` | Algum caminho termina sem `return`. |
