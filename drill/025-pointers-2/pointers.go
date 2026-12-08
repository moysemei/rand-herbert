// Package pointers2 practices pointers, value modification, and stacks.
package pointers2

// Account is a bank account; Balance is in reais.
type Account struct {
	Owner   string
	Balance int
}

// Abs returns the absolute value of n.
func Abs(n int) int {
	if n < 0 {
		return -n
	}

	return n
}

// MakeAbs changes the pointed value to its absolute value.
func MakeAbs(n *int) {
	*n = Abs(*n)
}

// Stack is a stack of runes: the last one pushed
// is the first one popped.
type Stack struct {
	items []rune
}

// Push adds a rune to the top of the stack.
func (s *Stack) Push(r rune) {
	s.items = append(s.items, r)
}

// Pop removes and returns the top rune.
// It returns 0 and false when the stack is empty.
func (s *Stack) Pop() (rune, bool) {
	if len(s.items) == 0 {
		return 0, false
	}

	last := len(s.items) - 1
	r := s.items[last]

	s.items = s.items[:last]

	return r, true
}

// IsBalanced reports whether brackets are correctly
// opened and closed in the proper order.
func IsBalanced(s string) bool {
	var stack Stack

	for _, r := range s {
		switch r {
		case '(', '[', '{':
			stack.Push(r)

		case ')', ']', '}':
			open, ok := stack.Pop()

			if !ok {
				return false
			}

			if r == ')' && open != '(' {
				return false
			}

			if r == ']' && open != '[' {
				return false
			}

			if r == '}' && open != '{' {
				return false
			}
		}
	}

	return len(stack.items) == 0
}

/* Claude, para o Drill 025, decidi utilizar as soluções fornecidas pelo ChatGPT para conseguir avançar e manter a continuidade dos drills.

Recebi as implementações de `Abs`, `MakeAbs`, `Push`, `Pop`, `IsBalanced` e também do refazer de `Fits`.

Quero deixar registrado que **essas soluções não foram construídas por mim de forma independente**, então não devem ser consideradas evidência de domínio dos conceitos.

Minha intenção é voltar posteriormente ao Drill 025 e estudar cada função com calma, especialmente a diferença entre devolver um valor e modificar uma variável por ponteiro, além da lógica de pilhas.

Gostaria que o próximo drill levasse isso em consideração, sem presumir que já consolidei ponteiros e pilhas apenas porque os códigos foram entregues.

Quero continuar evoluindo, mas preferi não transformar este exercício em mais um bloqueio na sequência de estudos.
*/
