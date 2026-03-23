# Repositório dos Estressados

Uma questão segue a seguinte estrutura:

```txt
[ ] `@label :marcadores`[Título](pasta/README.md)
```

## Marcadores

Cada marcador representa uma propriedade da questão.

```txt
  :[nível][nota][trilha][regra]

Categoria   Valores                  Padrão
----------- ------------------------ --------
Nível       1..n                     1
Nota        t=test, s=self, i=info   t
Trilha      =main, +=side            =
Regra       ?=mock, !=exam           ?
```

**Regras:**

- A ordem dos marcadores é livre.
- Marcadores omitidos usam o valor padrão. 
- Se um marcador for repetido, o último prevalece.

## Símbolos no TKO

```txt
Categoria   Código   Símbolo   Significado
----------- -------- --------- ---------------------
Nota        t        ●         test (automático)
            s        ○         self (aluno avalia)
            i        ◇         info
Trilha      =        ★         main
            \+       ☆         side
Regra       ?        ↺         mock
            !        ⊘         exam
```

Nível é representado apenas por número.

## Exemplos

```txt
Marcação   Significado
---------- ---------------------------
(default)  1 ponto, test, main, mock
:2         nível 2
:+         side
:!         exam
:s         self
:i         info
:3t+!      nível 3, test, side, exam
:2s        nível 2, self
```

## Questões <!-- +skill %40 =cpp =go =py -->

- [ ] <!--@busca       :1t=? -->[Estressados Operações I](./base/busca/README.md)
- [ ] <!--@contagem    :1t=? -->[Estressados Operações II](./base/contagem/README.md)
- [ ] <!--@manipulacao :2s=? -->[Estressados Operações III](./base/manipulacao/README.md)
- [ ] <!--@especiais   :3i+! -->[Estressados Operações IV](./base/especiais/README.md)
