# Review — Drill 025

## Veredito

Entregue na segunda, com os testes passando, inclusive os extras. Como você mesmo registrou, o código veio pronto do ChatGPT. Então eu conto este drill como entregue, mas não como evidência de domínio, exatamente como você pediu. O próximo drill parte daí.

## Processo

- **Você separou o que foi entregue do que foi aprendido.** Escreveu de onde veio o código, o que ainda não está firme (devolver × escrever pelo ponteiro, e a lógica da pilha) e o que o próximo drill não deve presumir. É a informação mais útil que eu podia receber: sem ela, eu leria os testes verdes como domínio e avançaria para um tema que ainda não tem base.
- **Você escolheu não deixar o drill virar um bloqueio.** Foi uma decisão consciente, e ela tem um custo que você mesmo apontou: o 025 ainda precisa ser feito pelas suas mãos. Isso é o que o 026 faz.

## Erros e melhorias

Como o código não é seu, aqui não tem erro seu para corrigir. No lugar disso, vai o roteiro de estudo que você pediu, e duas notas sobre o código que você recebeu.

**Roteiro de estudo** (responda de cabeça, depois confira rodando):

1. **`MakeAbs`:** por que o `*n` aparece dos dois lados de `*n = Abs(*n)`? O que aconteceria com `n = Abs(*n)`? E por que não tem `return`? (A tabela do `&` e do `*`, no review do 024, responde as três.)
2. **`Pop`:** por que a guarda `len(s.items) == 0` vem antes de tudo? Por que o topo é guardado em `r` **antes** do `s.items = s.items[:last]`? O que o `s.items[:last]` devolve, em palavras?
3. **`IsBalanced`:** rastreie `"([)]"` numa tabela com a pilha depois de cada rune. Em que volta ele devolve `false`, e por quê?

**[idiomático] Os três `if` do `IsBalanced` cabem num map.** O código recebido compara cada fechamento com o seu par em três `if` quase iguais. Com um map `fecha → abre` (`')': '('`), os três viram uma linha só, e um quarto tipo de parêntese seria só mais uma entrada no map, sem novo `if`. É a pergunta do drill 021: que representação deixa isso fácil?

**[idiomático] Quem usa a pilha não mexe no `items`.** O `IsBalanced` termina com `len(stack.items) == 0`, lendo o campo interno da pilha. Funciona porque está no mesmo pacote, mas a ideia de um tipo com métodos é que quem usa a pilha só fale com ela pelos métodos. Um `Len()` (ou o próprio `Pop`, como na referência abaixo) deixa o `items` como detalhe da pilha.

## Solução de referência

```go
// Package pointers2 practices returning versus writing through a pointer, and a stack.
package pointers2

// Abs returns the absolute value of n.
func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// MakeAbs replaces the value at n with its absolute value.
// *n goes down to the int; Abs does the math; *n = writes it back. No return.
func MakeAbs(n *int) {
	*n = Abs(*n)
}

// Stack is a stack of runes: the last one pushed is the first one popped.
type Stack struct {
	items []rune
}

// Push puts r on top of the stack.
func (s *Stack) Push(r rune) {
	s.items = append(s.items, r)
}

// Pop removes the top of the stack and returns it; ok is false when the stack is empty.
// Guard first, then save the top, then shrink: after shrinking, the top is gone.
func (s *Stack) Pop() (rune, bool) {
	if len(s.items) == 0 {
		return 0, false
	}
	last := len(s.items) - 1
	top := s.items[last]
	s.items = s.items[:last]
	return top, true
}

// IsBalanced reports whether the brackets in s are well closed.
// The map turns "which opening matches this closing?" into one lookup.
func IsBalanced(s string) bool {
	pairs := map[rune]rune{')': '(', ']': '[', '}': '{'}
	var open Stack
	for _, r := range s {
		switch r {
		case '(', '[', '{':
			open.Push(r)
		case ')', ']', '}':
			top, ok := open.Pop()
			if !ok || top != pairs[r] {
				return false
			}
		}
	}
	_, ok := open.Pop() // still something to pop: an opening was never closed
	return !ok
}
```

## Para levar

Testes verdes dizem que o código funciona, não quem entende o código. Você fez essa separação sozinho, e é por ela que o 026 refaz o 025 pelas suas mãos: com inteiros no lugar de runes e com um passo a mais antes do `Pop`.
