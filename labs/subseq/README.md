# subseq

Procure uma sequência dentro do vetor e retorne a primeira posição onde ela começa. Se não existir, retorne -1.

```go
func Subseq(arr []int, seq []int) int
```

## Exemplos

<!-- load tests.toml --tests-table 2 -->
<table><tr><th><code>      Entrada      </code>
</th><th><code>Saída</code>
</th></tr><tr><td valign="top"><pre>
[1,2,4,3] [8]
</pre></td><td valign="top"><pre>
-1
</pre></td></tr></table>

<table><tr><th><code>      Entrada      </code>
</th><th><code>Saída</code>
</th></tr><tr><td valign="top"><pre>
[1,2,4,3] [1,2]
</pre></td><td valign="top"><pre>
0
</pre></td></tr></table>
<!-- load -->
