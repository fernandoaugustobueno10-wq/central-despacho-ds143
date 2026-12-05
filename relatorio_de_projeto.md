
# Relatório de Projeto – Central de Despacho

**Disciplina:** DS143 – Estruturas de Dados II  
**Integrantes:** Fernando Augusto Bueno Canquerini e Fabricio Renan Plautz  
**Etapas 1 e 2 – Grade aberta e navegação com obstáculos**

## Etapa 1 – Grade aberta

## 1. Busca de chamados próximos

Para localizar os chamados, utilizamos um índice espacial (`espacial.go`) que divide o mapa em blocos de 25 × 25 células. A busca começa pelas regiões próximas das ambulâncias, evitando percorrer todos os chamados. Em blocos muito cheios, utilizamos uma seleção de candidatos reutilizada durante o turno (`candidatos.go`).

Localizar um bloco custa O(1), enquanto a busca depende da quantidade de blocos e candidatos examinados. Consideramos percorrer todos os chamados, mas descartamos essa alternativa pelo custo O(n) para cada ambulância.

## 2. Controle dos chamados expirados

Utilizamos um heap mínimo (`expiracao.go`) organizado pelo prazo dos chamados. Assim, conseguimos consultar rapidamente o próximo vencimento e remover os chamados expirados sem verificar toda a coleção.

A consulta ao menor prazo custa O(1), enquanto inserções e remoções do topo custam O(log n). Consideramos verificar o prazo de todos os chamados a cada turno, mas essa alternativa teria custo O(n), mesmo quando poucos estivessem vencidos.

## 3. Remoção de chamados pelo identificador

Implementamos uma tabela hash própria (`hash.go`) que relaciona o ID de cada chamado com sua posição no slice. Ao remover um chamado, substituímos sua posição pelo último elemento e atualizamos as referências na hash e no índice espacial.

As operações na hash possuem custo médio O(1), podendo chegar a O(n) em situações desfavoráveis. Consideramos buscar o ID diretamente no slice, mas isso exigiria uma busca linear O(n).

## 4. Distribuição dos alvos entre ambulâncias

Para evitar que duas ambulâncias escolham o mesmo chamado, mantemos os identificadores reservados durante cada turno (`despacho.go`). Na seleção, utilizamos uma pequena tabela hash própria para verificar se o candidato já foi escolhido (`estrategia.go`).

A consulta à reserva possui custo médio O(1). Uma alternativa seria percorrer a lista de IDs reservados para cada candidato, com custo O(a), sendo `a` a quantidade de alvos reservados.

## 5. Busca do hospital mais próximo

Como a primeira etapa não possui obstáculos, utilizamos a distância de Manhattan. Em `espacial.go`, pré-calculamos as distâncias de cada célula até o hospital mais próximo, permitindo consultas em O(1) após um processamento inicial proporcional à área do mapa.

Para ambulâncias ocupadas, também comparamos diretamente os hospitais disponíveis (`despacho.go`), com custo O(h), sendo `h` a quantidade de hospitais. O pré-processamento evita repetir essas comparações durante a avaliação de cada chamado.

## Etapa 2 – Navegação com obstáculos

Na segunda etapa, precisamos levar em conta os quarteirões bloqueados. A distância de Manhattan continua útil para estimar deslocamentos, mas deixou de ser suficiente para escolher os movimentos: um caminho aparentemente curto pode atravessar uma parede ou exigir um desvio grande. Para isso, acrescentamos uma estrutura de navegação e adaptamos a escolha dos chamados e o despacho das ambulâncias.

### 6. Representação dos bloqueios

Em `protocolo.go`, lemos os retângulos de bloqueio informados na abertura da partida. O `navegacao.go` converte essas regiões em um vetor de células bloqueadas, indexado pelas coordenadas da grade. Assim, a função `livre(x, y)` verifica se uma posição está dentro do mapa e se é transitável.

A consulta de uma célula é O(1), após criar a representação do mapa, que ocupa O(largura × altura) de memória. Preferimos essa representação a percorrer a lista de retângulos a cada movimento, pois a verificação de posições se repete muitas vezes durante as buscas.

### 7. Menor caminho até os hospitais com BFS

Para as ambulâncias que já transportam pacientes, utilizamos uma busca em largura (BFS) com múltiplas origens, implementada em `navegacao.go`. Colocamos os hospitais na fila inicial e percorremos as ruas livres. Dessa forma, calculamos, para cada célula alcançável, a distância real até o hospital mais próximo e guardamos a direção do próximo passo.

O pré-processamento tem custo O(V + E), em que V é a quantidade de células livres e E representa as conexões de movimentação entre elas. Como cada célula tem até quatro vizinhos, esse custo é proporcional ao tamanho do mapa. Depois do cálculo, a consulta da direção de uma ambulância ocupada é O(1).

Uma alternativa seria executar uma busca separada a cada turno para cada ambulância ocupada. Descartamos essa opção porque o mapa e os hospitais permanecem estáticos durante a partida, então seria processamento repetido.

### 8. Rotas até os chamados com A*

Para as ambulâncias livres, implementamos A* em `navegacao.go`. A busca prioriza posições pelo custo já percorrido mais uma heurística de distância de Manhattan até o chamado. Usamos um heap mínimo implementado no próprio projeto para controlar quais posições serão examinadas primeiro.

Em uma busca completa, a heurística de Manhattan não superestima a distância real em uma grade com movimentos ortogonais, e o A* pode encontrar um caminho mínimo. Entretanto, a implementação impõe limites de expansões para preservar o tempo de processamento por turno. Portanto, quando a busca é interrompida, a ausência de rota encontrada não significa necessariamente que o chamado seja inacessível.

Uma busca sem limite poderia explorar uma parte grande do mapa e comprometer o desempenho. A alternativa de seguir sempre a direção da menor distância de Manhattan também foi descartada porque poderia tentar atravessar obstáculos.

### 9. Escolha de chamados considerando obstáculos

Em `estrategia.go`, a pontuação continua levando em conta valor, prazo, tempo de ida, distância até o hospital e turnos restantes. Com obstáculos, utilizamos uma estimativa inferior para a ida: o maior valor entre a distância de Manhattan e a diferença absoluta entre as distâncias das duas posições ao hospital mais próximo.

Essa estimativa ajuda a rejeitar chamados que já são inviáveis mesmo no cenário mais favorável, antes de executar o A*. Ela não substitui o caminho real: o trajeto precisa ser validado pelo navegador antes de a ambulância receber o destino.

Continuamos utilizando o índice espacial e os candidatos selecionados por bloco para evitar avaliar todos os chamados em cada decisão. A tabela de reservas também impede a atribuição do mesmo chamado a mais de uma ambulância no turno.

### 10. Reaproveitamento de rotas e controle do tempo

Em `despacho.go`, guardamos a rota calculada para cada ambulância enquanto ela permanece no caminho esperado e com o mesmo alvo. Isso reduz a quantidade de buscas A* repetidas a cada turno. Se a posição ou o destino não corresponderem à rota armazenada, calculamos outra rota.

Também definimos limites de 6.000 expansões por rota e 90.000 expansões por turno. Se uma tentativa falhar, a ambulância pode testar outros chamados, até três tentativas no total. Quando não é possível escolher um movimento válido, o comando de permanência é utilizado.

Esses limites representam uma escolha entre qualidade da decisão e tempo de execução. Eles não garantem encontrar todas as rotas possíveis, mas reduzem o risco de um turno exceder o orçamento computacional.

### 11. Testes e resultados

Criamos testes para navegação, leitura dos bloqueios, escolha de destinos, despacho e integração entre os módulos. Os arquivos `navegacao_test.go`, `protocolo_bloqueios_test.go`, `estrategia_bloqueios_test.go` e `despacho_bloqueios_test.go` verificam especialmente os comportamentos introduzidos na Etapa 2.

O conjunto local contém 36 testes automatizados, executáveis com `go test ./... -count=1`. Também verificamos a análise estática com `go vet ./...`.

No `README.md`, registramos os resultados obtidos com o corretor de treinamento do professor: 45/45 na Etapa 1 e 15/15 adicionais na Etapa 2, totalizando 60/60 pontos técnicos de treinamento. A pontuação da correção definitiva pode ser diferente, pois outras sementes podem ser utilizadas.

### 12. Conclusão

Na Etapa 1, o maior desafio foi escolher chamados com eficiência em uma grande quantidade de dados. Na Etapa 2, tivemos que preservar esse desempenho e, ao mesmo tempo, respeitar os obstáculos do mapa. A combinação do índice espacial, da tabela hash, do heap de expiração, da BFS e do A* permitiu separar a organização dos chamados, a avaliação de destinos e a navegação efetiva.

O principal compromisso da solução está nos limites de busca: priorizamos tomar decisões dentro do tempo disponível, mesmo que algumas rotas viáveis possam deixar de ser encontradas em uma tentativa específica.
