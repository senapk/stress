# Formato do Repositório

Este repositório organiza questões de programação em pastas individuais dentro de `labs`. Cada pasta representa uma única função e deve conter enunciado, testes e código de referência.

## Estrutura

Cada questão deve seguir esta estrutura:

```txt
labs/nome_da_questao/
├── README.md
├── tests.toml
└── src/
    └── go/
        └── draft.go
```

O `README.md` principal organiza as questões por seção. Cada entrada deve seguir o formato:

```md
- [ ] `@nome_da_questao gain=N hard=N size=N type=make eval=test` [Título](labs/nome_da_questao/README.md)
```

Os campos de pontuação usam valores de 1 a 3:

- `gain`: utilidade pedagógica da questão.
- `hard`: dificuldade da lógica.
- `size`: tamanho da implementação.

Mantenha a ordem dos campos:

```txt
gain=N hard=N size=N type=make eval=test
```

## README da Questão

Cada questão deve ter um `README.md` curto, com título, descrição, protótipo em Go e a macro dos exemplos.

Modelo:

````md
# nome_da_questao

Descrição simples e direta da função.

```go
func NomeDaFuncao(param1 Tipo, param2 Tipo) TipoRetorno
```

## Exemplos

<!-- load tests.toml --tests-table 2 -->
<!-- load -->
````

Não escreva tabelas manualmente em `## Exemplos`. A tabela deve ser gerada pela macro:

```md
<!-- load tests.toml --tests-table 2 -->
<!-- load -->
```

## tests.toml

O arquivo `tests.toml` deve usar blocos `[[tests]]`.

O campo `input` deve ser uma string simples, exatamente como será enviada para a entrada padrão do programa. Não use vetor TOML para representar a entrada.

Correto:

```toml
[[tests]]
input = '[1,2,3,4] 4'
output = 'true'
```

Incorreto:

```toml
[[tests]]
input = ['[1,2,3,4]', '4']
output = 'true'
```

Vetores dentro do `input` devem aparecer sem espaços internos:

```toml
input = '[1,2,3] 2'
```

Para funções com vários parâmetros, coloque os valores na string na mesma ordem da assinatura da função.

Exemplo:

```go
func Inside(arr []int, target int) bool
```

```toml
input = '[1,2,3,4] 3'
```

Para dois vetores:

```go
func Subseq(arr []int, seq []int) int
```

```toml
input = '[1,2,4,3] [2,4]'
```

Para saída com múltiplas linhas, use string multilinha:

```toml
[[tests]]
input = '[1,2]'
output = """[1, 2]
[2, 1]"""
```

## Código

O código Go da questão deve ficar em:

```txt
labs/nome_da_questao/src/go/draft.go
```

O arquivo deve conter:

- `package main`
- imports necessários
- a função principal da questão
- `main()` lendo os parâmetros com `fmt.Scan`
- funções auxiliares necessárias

Vetores devem ser lidos como string e convertidos por uma função auxiliar:

```go
func ParseArray(s string) []int {
	var arr []int
	s = strings.Trim(s, "[]")
	if s == "" {
		return arr
	}
	for _, v := range strings.Split(s, ",") {
		i, err := strconv.Atoi(v)
		if err != nil {
			fmt.Println("Error parsing int:", err)
			continue
		}
		arr = append(arr, i)
	}
	return arr
}
```

Use marcadores para separar solução e rascunho quando necessário:

```go
func Inside(arr []int, target int) bool {
	// @DROP
	for _, v := range arr {
		if v == target {
			return true
		}
	}
	return false
	// @KEEP
	return false
}
```

## Testes

Para testar uma solução, use:

```sh
tko run labs/nome_da_questao/src/go/draft.go labs/nome_da_questao/tests.toml
```

Exemplo:

```sh
tko run labs/inside/src/go/draft.go labs/inside/tests.toml
```

## Prompt Para Outros Repositórios

Use este prompt para formatar outro repositório no mesmo padrão:

````md
Organize este repositório como um conjunto de questões TKO.

Cada questão deve ficar em uma pasta própria dentro de `labs`, com esta estrutura:

```txt
labs/nome_da_questao/
├── README.md
├── tests.toml
└── src/
    └── go/
        └── draft.go
```

Cada pasta deve representar uma única função.

O `README.md` da questão deve conter:

1. Título.
2. Descrição simples e direta.
3. Protótipo da função em Go.
4. Seção `## Exemplos` contendo apenas:

```md
<!-- load tests.toml --tests-table 2 -->
<!-- load -->
```

Não gere tabelas HTML nem exemplos renderizados manualmente.

O `tests.toml` deve usar:

```toml
[[tests]]
input = 'entrada como string simples'
output = 'saida esperada'
```

O campo `input` deve ser uma string simples, não um vetor TOML. Para vetores, use o formato sem espaços internos, como `[1,2,3]`. Para vários parâmetros, coloque-os na ordem da assinatura da função.

O código Go deve ficar em `src/go/draft.go`, com `package main`, a função da questão, `main()` lendo via `fmt.Scan` e auxiliares como `ParseArray` para converter strings no formato `[1,2,3]` para `[]int`.

No `README.md` principal, organize as questões em seções com marcadores, por exemplo:

```md
## Funções Simples <!-- @simple -->
## Manipulando laços <!-- @loop -->
## Filtrando e Transformando <!-- @filter -->
## Utilizando funções prontas <!-- @builtin-->
## Manipulando structs ou mapas <!-- @struct -->
```

Cada entrada do README principal deve seguir:

```md
- [ ] `@nome_da_questao gain=N hard=N size=N type=make eval=test` [Título](labs/nome_da_questao/README.md)
```

Use `gain`, `hard` e `size` com valores de 1 a 3:

- `gain`: utilidade pedagógica.
- `hard`: dificuldade lógica.
- `size`: tamanho da implementação.

Mantenha a ordem:

```txt
gain=N hard=N size=N type=make eval=test
```

Teste cada questão com:

```sh
tko run labs/nome_da_questao/src/go/draft.go labs/nome_da_questao/tests.toml
```
````
