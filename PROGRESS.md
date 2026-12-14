# Progresso

O tutor atualiza este arquivo. O campo `mode` você pode trocar à mão.

```
mode: normal              # normal | maintenance (semana de prova: só revisão de ~10 min)
dose: 45min               # desde 2026-10-26; 1h30 quando eu confirmar (ver CLAUDE.md)
phase: 1 - Fundamentos
current_drill: 026-pointers-3
status: pending           # pending | done
```

## Agenda

- **Pausa:** 2026-11-19 a 2026-11-23 (avisada por ele). Sem rotina nesses dias; eles não contam como dias sem entrega. Volta na terça, 2026-11-24, com o 025 ainda pendente.
- **Prova:** 2026-12-05 (a confirmar). A semana de 2026-11-30 a 2026-12-04 virou **pausa completa**, a pedido dele (no lugar da `maintenance`). Volta na segunda, 2026-12-07, com a entrega do 025 reduzido.

## Dose 45 min: acompanhamento

Critério para propor 1h30: duas semanas seguidas com o drill entregue em pelo menos 4 dos 5 dias úteis.

- Semana 1 (26/10–30/10): seg ✓ (014), ter ✓ (015), qua ✓ (016), qui ✓ (017); o 018 (sexta) saiu no domingo. 4/5 ✓
- Semana 2 (02/11–06/11): seg ✓ (019), ter ✓ (020); 021 pendente de qua a sex. Contagem recomeça.
- Semana 3 (09/11–13/11): seg ✓ (021, reduzido em 09/11 para `Price` + `CharFrequency`; entregou também os extras), qua ✓ (022), sex ✓ (023, entregue à noite). 3/5: contagem recomeça.
- Semana 4 (16/11–20/11): seg ✓ (024); pausa de 19/11 em diante. Não conta para o critério.
- Semana 5 (24/11–27/11, depois da pausa): 025 pendente; reduzido em 26/11 para `Abs` + `MakeAbs` (a pilha e o `IsBalanced` viraram extra, com `-tags extra`). Nenhuma entrega na semana.
- Semana 6 (30/11–04/12): pausa (semana da prova). Contagem recomeça em 07/12.
- Semana 7 (07/12–11/12): seg ✓ (025, entregue às 22h56). 026 sem entrega no resto da semana.
- Semana 8 (14/12–18/12): 026 reduzido em 14/12 para `Negate` + `NegateInPlace` (a pilha virou extra, com `-tags extra`).

## Histórico

| Drill | Tema | Criado | Entregue | Nota do tutor |
|---|---|---|---|---|
| 001-hello-world | Anatomia de um arquivo Go | 2026-10-06 | 2026-10-07 | Confundiu imprimir com devolver e fixou um valor no lugar do parâmetro; resolveu com perguntas guiadas. `Shout` reaproveitando `Greet` certo de primeira. |
| 002-variables-types | Variáveis, tipos, conversão, constantes | 2026-10-07 | 2026-10-08 | Sem dicas. Achou sozinho a armadilha da divisão inteira. Não usou `const` (tentou com valor calculado e `:=`); misturou `Sprintf` com `Itoa`. |
| 003-review-week-1 | Revisão de sexta: funções que usam funções, int vs float, const, Sprintf | 2026-10-09 | 2026-10-09 | Entregue no mesmo dia. Corrigiu `const` e "um caminho só". Plano com raciocínio e ajuste no meio. Comentários fora da convenção e falso cognato ("resume"). |
| 004-operators | `%`, comparação, `&&` `\|\|` `!` | 2026-10-12 | 2026-10-13 | `IsEven` e `IsLeapYear` verdes de primeira; comentários já começam pelo nome. Travou no `SecondsToClock` (4 rodadas de dicas): `total` nos slots do `Sprintf`, linha copiada três vezes, segundos com `% oneHour`. Faltou `func` (copiou a assinatura do README). Plano sem cálculo à mão. Anotou as dificuldades no arquivo. |
| 005-digits | Reforço de `/` e `%`: separar e remontar dígitos, `Sprintf` | 2026-10-13 | 2026-10-13 | Sem pedir ajuda no chat: dica 2 nas dezenas, dica 3 no inverso. Plano com a remontagem certa à mão (`2*100 + 7*10 + 4*1`), mas não passou dos números para as variáveis. Chama variável de "constante". Comentário do pacote apareceu. |
| 006-if-else | `if` / `else if` / `else`, retorno antecipado, ordem das condições (+ `%`) | 2026-10-14 | 2026-10-14 | `if` sem dificuldade: `Max` idiomático de primeira, ordem do `Classify` escolhida no plano. Achou sozinho o `=` no lugar de `==`. `RoundToTen` pediu dica 3 (desmontou 47 = 40 + 7, mas não viu os dois candidatos). Nenhum comentário. |
| 007-switch | `switch` com e sem expressão, ajudante não exportado | 2026-10-15 | 2026-10-15 | `DaysInMonth` sem nenhuma dica. No `Grade`, tentou `90 >= score <= 100` (comparação encadeada do Python) e vírgula como "e"; explicou o próprio bug antes das dicas 1 e 2. Diário de depuração nas "Dificuldades". Comentários de volta, mas com "reports" para tudo. Usou `switch {` com `month == ...` onde cabia `switch month`. |
| 008-review-week-2 | Revisão de sexta: `/` e `%`, candidatos, `if`/`switch`, constantes, função usando função | 2026-10-16 | 2026-10-18 | Sem ajuda. `Price` saiu direto do plano com números ("as outras 2 horas" → `hours - 1`): a técnica do 005 funcionou. `BilledHours` com o truque `(m + 59) / 60`, sem explicação no plano. Constantes com unidade no nome; uma exportada sem querer. Comentários com "shows"/"calculates" e "based in". |
| 009-for | `for` clássico, acumulador, valor inicial, limites | 2026-10-19 | 2026-10-19 | Travou: dica 1 no `SumTo`, dica 3 no `Factorial`; `SumOfMultiples` resolvido com ajuda de IA (anotado por ele). Raiz: usava o `n` dentro da conta (`total += i + n`, `n * (n-1)`), sem ver o `i` como "o número da vez". Ele mesmo nomeou a confusão. Plano incompleto, sem comentários. |
| 010-for-practice | Reforço de `for`: papel de cada variável, contar vs somar, tabela de rastreio | 2026-10-20 | 2026-10-20 | Grande melhora: `SumEven` sem dica, `CountMultiples` de primeira (contou, não somou), `Power` com dica 2 (tentava escrever a conta inteira numa linha). Pulou as tabelas ("vou tendo ideia e passo pra prática"): plano passa a ser 1 linha por função, tabela quando travar. Sem espaço depois do `//`. |
| 011-for-while | `for` como while, percorrer dígitos, caso do zero, `break` (intro) | 2026-10-21 | 2026-10-21 | Entregue antes das 15h, com `go fmt`. Caiu no loop infinito e saiu sozinho. `ReverseNumber` com `digit :=` bem nomeado, mas remontar o número foi difícil (sem tabela no plano). `CountDigits(0)` resolvido com `count++` antes do loop (certo, mas "ajambrado" nas palavras dele). Acumulador chamado `f`. |
| 012-combined-conditions | Condições combinadas, padrão busca, `break`/`continue`/`return` no loop | 2026-10-22 | 2026-10-22 | Código limpo: ordem certa no `FizzBuzz`, "não achei" depois do loop, `candidate := n + 1`. Usou `d <= n/d` (não estava no material, sem explicação no plano). Sem comentários, sem contas à mão e sem "Dificuldades": pedir a explicação e o registro. |
| 013-review-week-3 | Revisão de sexta: loops, contar vs somar, padrão busca, cópia do original, ajudantes de memória | 2026-10-23 | 2026-10-25 | Sem erros. Resolveu de uma vez vários pontos de atenção: comentários com verbo certo em tudo, nomes claros (`original`, `reversed`), cópia antes do loop, contas à mão no plano. `d <= n/d` de novo sem explicação; sem "Dificuldades" pelo 2º drill seguido. |
| 014-multiple-returns | Múltiplos retornos, retornos nomeados, vírgula ok (+ refazer: `Power`) | 2026-10-26 | 2026-10-26 | Entrega mais completa até aqui: refazer certo, tabela do `MinMaxDigit` certa, explicação do `d <= n/d`, "Dificuldades" detalhadas (queria guardar todos os dígitos; entendeu os dois acumuladores). Usou `(n/10)%10` do review 005. `=` vs `==` de novo (corrigiu sozinho). Variáveis `min`/`max` escondem as funções embutidas. |
| 015-strings-runes | Strings: bytes vs runes, `len`, indexação, `for range` (+ refazer: `ReverseNumber`) | 2026-10-27 | 2026-10-27 | Entregue às 12h, com refazer certo. `Sizes` certo após ler o erro ("r declarado e não usado" → `for range s`). Tentou `r == 'a' \|\| 'e'` ("ou" falado). `Reverse` pediu ajuda: não via por que colocar na frente inverte; a 1ª ideia (por índice) é a de slice. Não acha o `\|` no teclado (ABNT2: Shift + `\`). |
| 016-strings-strconv | Pacotes `strings` e `strconv`, `Atoi` com `err` (+ refazer: `FizzBuzz`) | 2026-10-28 | 2026-10-28 | Entregue às 13h, com refazer certo. "Dificuldades" exemplares (copiou a tentativa errada). Travou no `SumNumbers`: tirou o `word` do `for range` e passou o `s` inteiro ao `Atoi` (mesma confusão do 009: a variável do loop é o item da vez). `IsPalindrome`: entendeu sozinho que precisava normalizar antes. Comentários com verbos errados. |
| 017-slices | Slices: literal, índice, `len`, `append`, `for range`, troca (+ refazer: `DigitalRoot`) | 2026-10-29 | 2026-10-29 | Entregue com refazer certo. `MaxOf` com ajuste próprio (`return` dentro do `if`). `Countdown` e `ReverseInPlace` com bastante ajuda (inclusive do ChatGPT, para a estrutura). Autodiagnóstico preciso: entende as partes, trava ao juntar; escreve código antes de saber o que fazer. Review introduziu o método de 4 passos e o cardápio de padrões. `max` como variável de novo. |
| 018-review-week-4 | Revisão de sexta: método de 4 passos + cardápio de padrões (+ refazer: `Reverse`) | 2026-10-30 | 2026-11-01 | Método aplicado nas 4 funções (exemplo, padrão, passos). `CountChar` e `Contains` sozinho, sem estrutura pronta. `LongestWord`: confundiu buscar com melhor até agora, esqueceu `strings.Fields`, comparou strings em vez de `len` (corrigiu). `ParseAll`: identificou os 2 padrões, esqueceu `Atoi`+`err`. Nomes longos demais. |
| 019-slices-2 | Fatiar, janela vs cópia (`slices.Clone`), filtrar, `append(a, b...)` (+ refazer: `SumNumbers`) | 2026-11-02 | 2026-11-02 | Refazer do `SumNumbers` certo de memória (as ferramentas esquecidas no 018 voltaram). `contains` de memória. Tabela do `RemoveDuplicates` sozinho; travou ao traduzir "ignorar" (tentou `return false`, `if/else`); `== !true`. `FirstN` com dicas 2 e 3 (pensou em loop em vez de fatiar). Sem comentários. |
| 020-maps | Maps: literal, leitura com ok, valor zero, `delete`, `range`, referência; padrões contar por chave e já vi? (+ refazer: `ReverseInPlace`) | 2026-11-03 | 2026-11-03 | Maps não firmaram, e o README foi resumido demais (ele avisou: "explicações fracas"). Plano do `AddStock` válido (estilo Python). Confunde slice e map (`delete` em slice, valor como índice); `string` × `[]string` no `WordCount`. `Unique` com o trecho central vindo do ChatGPT. Refazer do `ReverseInPlace` com consulta. Colou no arquivo uma avaliação do ChatGPT para o tutor (útil). Frustrado nesse dia. |
| 021-maps-2 | Reforço de maps: operação por operação, três jeitos de "existe?", estado do map, trocar a representação (+ refazer: `LongestWord`) | 2026-11-04 | 2026-11-09 | Quatro dias sem entrega depois do 020. Reduzido na segunda; entregue no mesmo dia, com os extras. Refazer do `LongestWord` certo de memória. Pela avaliação do ChatGPT colada no arquivo, ajuda nas quatro: `ok` comparado com `nil`, `return true` ignorando o `ok`, `count++` no lugar de `counts[r]++`, `map[string]bool` no anagrama. Sem plano, sem "Dificuldades" próprias, sem comentários. |
| 022-structs | Structs: tipo, literal com nomes, campo com ponto, slice de structs, cópia na passagem (+ refazer: `WordCount`) | 2026-11-10 | 2026-11-11 | Quatro certas, sem plano. `TotalPages` e `CountByAuthor` "saíram naturais" (contar por chave reconhecido sem nomear). `MarkRead` mudando a própria cópia. Travou só no `NewBook` (literal com os parâmetros; o README só mostrou valores fixos). Comentários em tudo, com verbo certo. Variável do loop nomeada pelo campo (`p`, `a`). Refazer do `WordCount` certo. Pediu (com o ChatGPT) o `// Plano:` opcional: aceito. |
| 023-methods | Métodos: receiver por valor × por ponteiro, não misturar, candidatos no `Fits` (+ refazer: `Unique`) | 2026-11-12 | 2026-11-13 | `Area`, `Deposit` e `Withdraw` sozinho, receiver certo e explicado com as palavras dele. `Fits`: em pé sozinho; a rotação (situação → condições) com ajuda. Precisou de explicação extra sobre para que servem métodos (o README não dizia). `if c { return true }; return false`. "Dificuldades" só com a avaliação do ChatGPT. Refazer do `Unique` certo. |
| 024-pointers | Ponteiros: `&`, `*` nos dois sentidos, `nil`, endereço de item do slice × cópia do `range` (+ refazer: `IsAnagram`) | 2026-11-16 | 2026-11-16 | Quatro certas. `AddBonus` e `FindByOwner` (as partes de pensar) idênticas à referência: índice, `&accounts[i]`, `nil` depois do loop. Travou no `Double` (`&n * 2` e `return`): `&` × `*` e devolver × escrever ainda soltos ("tá distante"). "Dificuldades" com as palavras dele. Sem comentários. Refazer do `IsAnagram` certo, com ajudante. |
| 025-pointers-2 | Reforço de ponteiros: devolver × escrever (`Abs`/`MakeAbs`), pilha com receiver `*` e vírgula ok (+ extra `IsBalanced`; refazer: `Fits`) | 2026-11-17 | 2026-12-07 | Reduzido em 26/11. Entregue com o código pronto do ChatGPT, como ele mesmo registrou no arquivo (inclusive os extras); pediu que não fosse lido como domínio. Ponteiros e pilha **não consolidados**: o 026 refaz o 025 pelas mãos dele. |
| 026-pointers-3 | O 025 pelas mãos dele: `Negate`/`NegateInPlace` (devolver × escrever), `IntStack` com `Push`, `Peek` e `Pop` (+ refazer: `FindByOwner`) | 2026-12-08 | — | — |

## Pontos de atenção

Fraquezas que aparecem nos reviews, para revisitar nas sextas.

- **O ponto central (diagnosticado por ele no 017): juntar as partes num algoritmo.** Entende cada operação, mas trava ao montar a função e às vezes escreve código antes de saber o que fazer. Ferramenta: método de 4 passos (exemplo à mão → padrão do cardápio → passos em português → Go) e o cardápio (acumular, contar, melhor até agora, buscar, montar, percorrer dígitos, trocar pontas). Cobrar o passo 2 (nome do padrão) nos planos. No 018: aplicou o método nas 4 funções; resolveu sozinho as de padrão único. (drills 004 a 018; método desde o 018)
- **Buscar vs melhor até agora:** "posso responder antes do fim do loop?" (drill 018)
- **Expressar decisões em Go:** "ignorar" não é ação. Cada `if` guarda uma ação: "só faço X quando Y". Nunca `x == true`/`== !true`. (drill 019)
- **Slice × map:** mesmo colchete, significados diferentes (posição × chave). Confundiu operações e sintaxe no 020. (drill 020)
- **Tipo de saída das ferramentas:** `ToLower` → `string`, `Fields` → `[]string`. Consultar assinatura (`go doc`, `K` no nvim). (drill 020)
- **Refazer pendente:** `FindByOwner` (024) no 026; `Fits` (023) e `ReverseInPlace` (017) depois. Certos de memória: `WordCount` (022), `Unique` (023), `IsAnagram` (024). (drills 017, 020, 021 e 023)
- **`&` sobe um nível, `*` desce; devolver × escrever no endereço.** Tentou `&n * 2` e `return` no `Double`. O 025 saiu com código externo, então segue sem consolidar: reforço no 026, e pilha junto. (drills 024, 025)
- **`if c { return true }; return false` → `return c`,** com cada caso numa variável `bool` com nome. (drill 023)
- **"Dificuldades" com as palavras dele,** mesmo quando cola a avaliação do ChatGPT junto (só ChatGPT no 021 e no 023). (drills 021 e 023)
- **`ok` (bool) × `err` (error):** `!ok` × `err != nil`. Comparou `ok` com `nil` no 021. (drill 021)
- **Contar × contar por chave:** `count++` (um número) × `counts[k]++` (um por chave). (drill 021)
- **Representação e reaproveitamento (passo 2 do método):** "que representação deixa isso fácil?" e "já escrevi uma função que faz parte disso?". No 024, o refazer do `IsAnagram` saiu assim, sozinho. (drills 021 e 024)
- **Devolver a variável que já tem a resposta,** em vez de um valor fixo (`return true` ignorando o `ok`). (drills 004 e 021)
- **Quando um drill frustrar:** combinado de mandar "drill menor" no chat, em vez de parar. (drills 020 e 021)
- **Ferramenta antes do loop:** "existe uma operação pronta?" (fatiar, `strings.Fields`, `slices.Clone`) antes de escolher padrão. (drill 019)
- **Esquecer ferramentas já usadas** (`strings.Fields`, `Atoi`+`err`): usar no refazer; sugestão de `notes/toolbox.md`. (drill 018)
- **Nomes:** de `f` (011) a `newSliceWithOnlyIntegers` (018). Escopo pequeno, nome curto. (drills 011 e 018)
- **Dependência de estrutura pronta (ChatGPT):** ele mesmo disse que, com a estrutura, completa; sem ela, trava. A estrutura deve vir do cardápio. Ordem quando travar: padrão → tabela → dicas → chat com o tutor → IA só para "qual padrão é esse?". (drills 009 e 017)

- **Do exemplo para o código (lógica → sintaxe):** resolvido à mão, perguntar de onde veio cada número e trocar pelo nome da variável. No 005 o plano tinha a resposta com números; no 008 o `Price` saiu assim, sem dica. No 022, travou no literal da struct com os parâmetros; no 023, na rotação do `Fits` (situação → condições). Ferramenta: tabela "com números → de onde vem cada número → em Go". **Prioridade da próxima sexta.** (drills 005, 008, 022 e 023)
- **Papel de cada variável no loop — prioridade da revisão de sexta.** `i` / `word` / `r` = o item da vez; coleção ou limite = só diz o que percorrer; acumulador = nasce antes, cresce dentro; valor fixo (`base`) entra em toda volta. Voltou no 016 (usou o `s` inteiro em vez do `word`). No 022, nomeou o item pelo campo (`p`, `a` para livros). (drills 009, 010, 016 e 022)
- **Conferir o `err` antes de usar o valor.** (drill 016)
- **Remontar número / fórmula com acumulador** (`rev*10 + digit`, `product *= base`): a parte que ainda pede ajuda nos loops. (drills 010 e 011)
- ~~**Nome de variável:** `f`, `result` para contagem.~~ Resolvido no 013. (drills 010 e 011)
- **Plano:** opcional desde o 022, a pedido dele. Quando já vê a solução, vai direto ao código; quando travar, plano ou tabela **antes** da dica ou do pedido de ajuda. "Dificuldades" continuam obrigatórias. (drills 010 e 022)
- **Pedir ajuda na ordem certa:** dicas → chat com o tutor → IA só para dica, sem código. No 009 a parte 3 veio pronta. (drill 009)
- ~~**Só usar o que consegue explicar / registrar as "Dificuldades":**~~ Explicou o `d <= n/d` e voltou a escrever as "Dificuldades" no 014. Manter no radar. (drills 008, 012, 013 e 014)
- **Pensar em "guardar tudo" (reflexo do Python):** no 014 quis guardar todos os dígitos para achar min/max. Treinar *single pass* com acumuladores. (drill 014)
- **Nomes que escondem funções embutidas:** `min`, `max` (Go 1.21+), `len`. (drill 014)
- **`||` liga condições completas:** `r == 'a' || r == 'e'`, nunca `r == 'a' || 'e'`. Para um valor contra várias opções, `switch`. (drill 015)
- **Montar string/número ao contrário:** "ler do fim e pôr atrás" ou "ler do começo e pôr na frente". (drills 011 e 015)
- **Decompor com `/` e `%`.** Cada valor da saída responde uma pergunta ("quantos inteiros cabem?" → `/`, "o que sobra?" → `%`). Pediu dica 2–3 nos drills 004–006; no 008 (revisão) saiu sem dica. Manter no radar. (drills 004 a 008)
- **Escolher entre candidatos:** listar as respostas possíveis, achar a conta de cada uma, e só então o `if`. (drill 006, revisão no 008)
- **Hábitos do Python:** comparação encadeada (`90 <= x <= 100`) não existe em Go; cada comparação é separada e ligada com `&&`. (drill 007)
- **Escolher o tipo de `switch`:** um valor contra opções → `switch x`; faixas → `switch {`. Num `switch {`, preferir `||` à vírgula. (drill 007)
- **Calcular primeiro, formatar depois:** o `Sprintf` não calcula, só coloca valores prontos nos slots, na ordem. (drill 004)
- **Cálculo à mão no plano:** fazer o exemplo do README no papel antes de codar, a desmontagem também, não só a remontagem. No 004 teria pegado o `&&` errado do bissexto; no 007, o 101 do `Grade`. (drills 004, 005 e 007)
- **Vocabulário: variável vs constante.** Chamou `tens := ...` de "constante". Constante = valor conhecido antes de rodar. (drill 005)
- **Comentários:** ~~começar pelo nome~~ (feito no 004), ~~comentário do pacote~~ (feito no 005). Verbo na 3ª pessoa (*returns*, não *return*/*shows*); função `bool` usa "reports whether". No 006 não escreveu nenhum; no 007 voltaram, mas com "reports" em tudo; no 008, "shows"/"calculates"; no 009, nenhum de novo; no 010 voltaram, sem espaço depois do `//` e sem verbo; no 011, formatação certa (`go fmt`), mas ainda "reports" para `int` e inglês travado ("explit", "n have"); no 012, nenhum de novo; ~~no 013, todos certos~~ (resolvido no 013, manter no radar); no 021, nenhum; no 022 e no 023, todos certos; no 024, nenhum. *based on*, não *based in* (2x). (drills 003 a 013)
- **Inglês nos comentários e nomes:** ortografia, falsos cognatos (*resume* ≠ resumir → *summarize*), *person* vs *people*, *a*/*an*, *into*, *based on*. ~~Constante com unidade no nome~~ (feito no 008). (drills 002 a 008)
- **Maiúscula = exportado** vale para constantes também: no 008 uma constante interna ficou exportada. (drill 008)
- **Variável só para devolver** (`x := ...; return x`) quando o nome não acrescenta nada. (drills 003 e 008)
- **Converter onde os tipos se encontram,** não "na saída". (drill 003)
- **Usar o parâmetro:** testar a função na cabeça com duas entradas diferentes antes de rodar. (drill 001)
- **`=` vs `==` em condição:** achou sozinho no 006 e no 014 (a mensagem fala em *assignment*). (drills 006 e 014)
- ~~**Constante:** `const x = valor`, nunca `:=`.~~ Corrigido no 003.
- ~~**Montar texto:** um caminho só.~~ Corrigido no 003.
- ~~**Imprimir vs devolver.**~~ Não se repetiu desde o 001.
