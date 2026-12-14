# Drill 026 — Ponteiros 3: o 025 pelas suas mãos

## Antes de tudo: refazer de memória (~15 min)

Do drill 024: **`func FindByOwner(accounts []Account, owner string) *Account`**: o endereço da conta daquele dono **dentro do slice**, ou `nil` se não existir.
- Com `[{Ana 100} {Bia 50}]`, `FindByOwner(accs, "Bia")` → aponta para `accs[1]`. Mudar o saldo por esse ponteiro muda o slice.
- `FindByOwner(accs, "Caio")` → `nil`

Crie o arquivo **`redo/redo.go`**, com **`package redo`** e este tipo:

```go
// Account is a bank account; Balance is in reais.
type Account struct {
	Owner   string
	Balance int
}
```

Não abra o `pointers.go` nem o `REVIEW.md` do drill 024. Se travar por 10 minutos, anote no código o que tentou, e aí pode consultar. Para testar: `cd redo` e `go test -v`.

Num dia ruim, pule direto para o drill.

## Hoje

Fazer com as suas mãos o que o 025 trouxe pronto: entregar o resultado com `return` ou escrevendo no endereço, e montar uma pilha, agora de inteiros e com um passo a mais (`Peek`) antes do `Pop`.

**A regra de hoje:** não abra o `pointers.go` nem o `REVIEW.md` do drill 025 enquanto faz este. Eles são o último recurso, depois das dicas e depois de escrever no código o que você tentou.

## O que é

**O `&` e o `*`, nível por nível** (o papel com o endereço e a casa, do review do 024):

| Expressão | Tipo | O que é | No papel e na casa |
|---|---|---|---|
| `x` | `int` | o número | a casa |
| `&x` | `*int` | o endereço de `x` | o papel com o endereço |
| `n`, dentro de `F(&x)` | `*int` | uma cópia do endereço | outro papel, mesmo endereço |
| `*n` | `int` | o número que está no endereço | ir até a casa |

**O `&` sobe um nível** (do valor para o endereço). **O `*` desce um nível** (do endereço para o valor). Dentro de uma função que recebe `n *int`, o número é sempre `*n`: tanto para ler (`*n > 0`) quanto para escrever (`*n = 7`).

**Dois jeitos de entregar o resultado:**

| | Devolve | Escreve no endereço |
|---|---|---|
| Assinatura | `func F(n int) int` | `func F(n *int)` |
| Entrega com | `return valor` | `*n = valor` |
| Quem chama | `y := F(x)`: o `x` não muda | `F(&x)`: o `x` muda |
| `return` | obrigatório, com valor | nenhum |

**A pilha de hoje** guarda inteiros, e só se mexe no **topo** (o fim do slice):

```go
// IntStack is a stack of ints: the last one pushed is the first one popped.
type IntStack struct {
	items []int
}
```

| Quero... | Na sua pilha | O que acontece | Em Python |
|---|---|---|---|
| empilhar | `s.Push(7)` | entra no topo (o fim do slice) | `stack.append(7)` |
| **olhar** o topo | `top, ok := s.Peek()` | devolve o topo **sem tirar**; `ok` é `false` se estiver vazia | `stack[-1]` (com a pilha vazia: `IndexError`) |
| **tirar** o topo | `top, ok := s.Pop()` | devolve o topo **e tira**; `ok` é `false` se estiver vazia | `stack.pop()` |

As ferramentas de slice que você vai usar (todas de drills anteriores): `append(s, x)` (017), o último índice `len(s)-1` e a janela `s[início:fim]`, que vai do `início` até **antes** do `fim` (019).

**O estado da pilha, chamada a chamada:**

| chamada | devolve | `items` depois |
|---|---|---|
| `var s IntStack` | | `[]` |
| `s.Peek()` | `0, false` | `[]` |
| `s.Push(10)` | | `[10]` |
| `s.Push(20)` | | `[10 20]` |
| `s.Peek()` | `20, true` | `[10 20]` (**não mudou**) |
| `s.Pop()` | `20, true` | `[10]` |
| `s.Pop()` | `10, true` | `[]` |
| `s.Pop()` | `0, false` | `[]` |

## Por que é assim

- **`Peek` e `Pop` separados:** olhar e tirar são perguntas diferentes. Às vezes você quer decidir pelo topo antes de mexer nele. E o `Pop` é o `Peek` mais um passo (encolher a pilha), então quem já fez o `Peek` tem metade do `Pop` pronta.
- **Todos os métodos com `*`:** o `Push` e o `Pop` mudam o `items`, então precisam do `*`. O `Peek` só lê, mas leva `*` também, pela regra do drill 023: um tipo, um tipo de receiver.

**Para que serve num backend de verdade:** o histórico de "desfazer" de um editor é uma pilha. O `Peek` mostra o que **seria** desfeito sem desfazer nada, e o `Pop` desfaz. Leitores de JSON e de expressões usam o mesmo par: olhar o próximo item, e só então decidir se o consomem.

## Como se usa

Exemplo de outro assunto (o mesmo do drill 024): uma função que **escreve** no endereço, com uma condição.

```go
package game

// Clamp lowers *n to limit when it is bigger. It changes the caller's variable.
func Clamp(n *int, limit int) {
	if *n > limit { // *n reads the int at the address
		*n = limit // *n = ... writes at the address
	}
}
```

**Rastreando**, linha a linha:

| linha | `score` |
|---|---|
| `score := 80` | 80 |
| `Clamp(&score, 100)` | 80 (80 não é maior que 100: nada muda) |
| `Clamp(&score, 50)` | **50** |

Nenhuma linha escreve `score =`, e ele muda mesmo assim: quem muda é quem tem o endereço.

## Armadilhas

- **`&` no lugar de `*` dentro da função.** Com `n *int`, o número é `*n`. O `&n` é o endereço do endereço.
- **`n = ...` no lugar de `*n = ...`.** O primeiro tenta trocar o endereço; o segundo escreve no endereço.
- **`return` numa função que escreve.** Ela não tem tipo de retorno, então não devolve nada.
- **Um `Peek` que tira.** Se depois do `Peek` a pilha mudou, ele virou um `Pop`.
- **Encolher antes de guardar.** No `Pop`, depois que o slice encolhe, o topo não está mais lá para ser lido.
- **Ler o topo de uma pilha vazia:** `panic: index out of range [-1]`. A pergunta "está vazia?" vem antes.

## O problema

> **Versão reduzida (14/12).** Para entregar, bastam o **`Negate`** e o **`NegateInPlace`** (uns 10 minutos): só eles são cobrados pelo `go test -v`. A pilha (`Push`, `Peek` e `Pop`) virou **extra**: se quiser fazer, rode `go test -v -tags extra`, que testa tudo.

Crie o arquivo **`pointers3.go`** nesta pasta, com **`package pointers3`**. Se for fazer os extras, inclua também o tipo `IntStack`, exatamente como está no "O que é".

1. **`func Negate(n int) int`**: devolve `n` com o sinal trocado.
   - `Negate(5)` → `-5`; `Negate(-3)` → `3`; `Negate(0)` → `0`
2. **`func NegateInPlace(n *int)`**: troca o sinal do valor que está no endereço `n`.
   - `x := 5`, `NegateInPlace(&x)` → `x` vale `-5`
3. **Extra: `func (s *IntStack) Push(n int)`**: põe `n` no topo.
4. **Extra: `func (s *IntStack) Peek() (int, bool)`**: devolve o topo com `true`, **sem tirar**. Com a pilha vazia, `0, false`.
5. **Extra: `func (s *IntStack) Pop() (int, bool)`**: devolve o topo com `true` **e tira**. Com a pilha vazia, `0, false`.
   - As sequências da tabela "O estado da pilha".

O `Negate` é a vitória rápida, e o `NegateInPlace` é a parte de pensar da versão reduzida: **já tenho uma função que faz parte disso?** Nos extras, a mesma pergunta vale para o `Pop`.

## Checklist

- [ ] Comentário do pacote e de cada função.
- [ ] Se travar: `// Plano:` ou tabela **antes** de abrir uma dica ou pedir ajuda.
- [ ] No fim do arquivo, as suas **"Dificuldades"**, com as suas palavras ("nenhuma", se for o caso).
- [ ] Nesta pasta, `go test -v` mostra `PASS` nos dois testes (`Negate` e `NegateInPlace`).
- [ ] Se fez os extras: `go test -v -tags extra` mostra `PASS` em todos.
- [ ] Se fez o "refazer": `cd redo` e `go test -v` mostra `PASS`.
- [ ] Na raiz do repo:

  ```
  go fmt ./...
  git add .
  git commit -m "drill 026: pointers 3"
  git push
  ```
