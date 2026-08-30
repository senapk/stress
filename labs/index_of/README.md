# index_of

Retorne a primeira posição onde o valor aparece no vetor. Se o valor não existir, retorne -1.

```go
func IndexOf(arr []int, target int) int
```

## Exemplos

<!-- load tests.toml --tests-table 2 -->
<table><tr><th><code>        Entrada        </code>
</th><th><code>Saída</code>
</th></tr><tr><td valign="top"><pre>
[-1,-50,-1,-99] -50
</pre></td><td valign="top"><pre>
1
</pre></td></tr></table>

<table><tr><th><code>        Entrada        </code>
</th><th><code>Saída</code>
</th></tr><tr><td valign="top"><pre>
[-1,-50,-1,-99] -99
</pre></td><td valign="top"><pre>
3
</pre></td></tr></table>
<!-- load -->
