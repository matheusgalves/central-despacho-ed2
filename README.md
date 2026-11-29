# central-despacho-ed2

# Decisões que o seu projeto precisa tomar

## Achar os chamados abertos próximos de cada ambulância

Estrutura: duas KD-Trees de 2 dimensões (x, y), uma para os chamados
graves (valor >= 40) e outra para os comuns. A KD-Tree é uma árvore
binária de busca que alterna a coordenada comparada a cada nível. A raiz
separa por x, os filhos por y, os netos por x de novo, e assim por diante.

A separação em duas árvores vem para otimizar o critério de escolha, pois a ambulância vai
ao chamado de maior nota, valor / (distância até o chamado + distância do
chamado ao hospital mais próximo + 1). Um grave (60 a 100) vale
mais que vários comuns (1 a 20) mesmo estando mais longe, mas o mais
próximo numa árvore única quase nunca é grave. Com duas árvores,
cada busca devolve direto o comum e o grave mais próximos e desempatamos os dois pela nota.

Custo por turno:
- Inserir: descer da raiz comparando a coordenada do nível até achar um
  filho vazio. O(profundidade), O(log n) esperado. Medido no estresse
  (~1 milhão de nós): profundidade média 27, o esperado para uma árvore
  montada em ordem aleatória.
- Remover (recolhidos e graves vencidos): descer pela posição até achar o
  id, O(log n) esperado. Se o nó tem filhos, ele é trocado pelo mínimo da
  coordenada do nível numa das subárvores, o que pode visitar parte dela.
  Os comuns vencidos não são removidos (ver a seção de expiração).
- Achar o chamado mais próximo de uma ambulância:
  1) descer primeiro pelo lado da consulta, guardando o melhor candidato
     (o que ainda dá para alcançar dentro do prazo);
  2) na volta, só visitar o outro lado se a distância até o plano de corte
     for menor que a do melhor candidato (poda).
  Custo: O(log n) típico (medido: ~45 nós visitados por busca). O pior
  caso é O(n), quando nenhum nó passa no filtro de prazo e a poda nunca
  dispara; a remoção dos graves vencidos evita esse caso na prática.

Alternativa descartada: BST comum (ou AVL) ordenada por uma coordenada,
por exemplo x. A distância de Manhattan depende das duas coordenadas: um
chamado com x próximo pode estar longe em y. A BST só consegue restringir
a busca a uma faixa |x - x_ambulância| <= d e precisa examinar todos os
chamados dessa faixa, que no estresse são colunas inteiras do mapa com
milhares de chamados. O custo por ambulância cresceria com o número de
chamados na faixa e estouraria o p99. A KD-Tree mantém a inserção e a
descida de uma BST, mas, ao alternar x e y, cada nível corta o plano ao
meio numa direção diferente, e a poda funciona nas duas dimensões.


## Descartar os chamados que expiraram sem varrer todos eles

Estrutura: lista por prazo (slice criado no INICIO com turnos + 1
posições, indexado pelo turno do prazo), cada posição com os ids que
vencem naquele turno.

Custo por turno: inserir um chamado é O(1) amortizado (append na lista do
seu prazo). No turno t, processar a lista do prazo t-1: para cada id,
retirá-lo da tabela hash (O(1) esperado; se não estiver lá, já foi
recolhido e é ignorado) e removê-lo da árvore de graves (O(log n)
esperado, e a árvore é pequena; se o chamado era comum, a remoção não
acha o id e custa só a descida). Turnos sem expiração custam O(1).

Os comuns vencidos continuam na árvore, pois a busca
já descarta chamados com prazo vencido, então eles não mudam nenhuma
decisão. Com isso, economizamos remoções na árvore, que custam mais. Os graves precisam ser removidos, pois como têm prazo curto, a árvore de
graves viraria quase só chamados mortos, e uma busca sem candidato válido percorreria dezenas de milhares de nós.

Alternativa descartada: remover os vencidos também da árvore de comuns.
Medido no estresse e com ~1000 vencimentos por turno, a remoção (que troca
o nó pelo mínimo de uma subárvore) era um terço do processador e gerava
turnos de 6 a 11 ms, o que prejudicava o p99.

## Remover um chamado que outra equipe recolheu, sabendo só o id

Estrutura: tabela hash própria, de id para (x, y) do chamado, com
endereçamento aberto e sondagem linear. Sem usar map. A remoção desloca
as chaves seguintes para trás (sem lápides), e a tabela cresce para o
próximo primo acima do dobro quando passa de 70% de ocupação.

Custo por turno: para cada id de RECOLHIDOS, retirá-lo da tabela (O(1)
esperado) e, com o (x, y), remover o chamado da KD-Tree descendo pela
posição até achar o id (O(log n) esperado). A tabela não guarda se o
chamado é grave, então a remoção é tentada nas duas árvores; na errada
custa só a descida. Se o id não estiver na tabela, ignora. Como as
ambulâncias reavaliam o alvo a cada turno, não há mais nada a atualizar.

Alternativa descartada: guardar na tabela um ponteiro para o nó da
árvore. Quando um nó com filhos é removido, o conteúdo do mínimo da
subárvore é copiado para ele, então o ponteiro de outro chamado passaria
a apontar para o lugar errado. A posição (x, y) não muda e sempre guia a
descida até o nó certo.

## Evitar que duas ambulâncias da equipe sigam para o mesmo chamado

Decisão: não evitar. Cada ambulância livre escolhe seu alvo de forma
independente, e duas podem seguir para o mesmo chamado.

Por que funciona: o alvo é reavaliado a cada turno, então a ambulância
que perde a disputa só desperdiça os turnos já andados e quando o chamado
aparece em RECOLHIDOS, ela escolhe outro. As disputas são quase sempre
por graves (~96% no estresse), e os graves se concentram em torno de
alguns pontos do mapa. Por isso, a perdedora já está perto de outros
graves, e a disputa custa pouco.

Custo por turno: nenhum além das buscas de cada ambulância.

Alternativa descartada: reservar o chamado escolhido durante o turno
(campo de reserva no nó, ignorado pelas buscas seguintes e apagado no fim
do turno). Medido: +2,7% de pontos no medio e nenhum ganho no estresse.
Com a reserva, o bot recolheu ~20% mais chamados, mas cada um valeu ~18%
menos: a perdedora era desviada para um comum próximo, em vez de seguir
perto dos graves. A busca também ficava mais cara, pois ia mais longe
quando o melhor grave estava reservado.

Também descartado: guardar o alvo de cada ambulância entre turnos
(~30% menos pontos que o ingênuo no medio, porque a ambulância ignorava
os chamados novos que surgiam mais perto no caminho).

## Achar o hospital mais próximo de uma ambulância ocupada

Estrutura: slice (lista) com as coordenadas dos hospitais, lido no INICIO,
mais o hospital de destino de cada ambulância (indexado pelo id dela).

Custo por turno: quando uma ambulância fica ocupada, varrer os H
hospitais (H <= 20) e guardar o de menor distância como destino dela,
O(H). Nos turnos seguintes ela só segue para o destino guardado, O(1): na
grade aberta, o hospital escolhido continua sendo o mais próximo durante
o trajeto. O destino é apagado quando ela volta a ficar livre. A nota
também varre os hospitais para os dois candidatos (comum e grave) de cada
ambulância livre: no estresse, no máximo 100 ambulâncias x 2 x 20
comparações por turno.

Alternativa descartada: calcular o hospital mais próximo de cada chamado
na inserção. Também é O(H), mas para os ~1000 chamados novos de cada turno
do estresse, enquanto a varredura sob demanda só olha os candidatos que
realmente são avaliados.

# Etapa 2

Na etapa 2 o mapa tem bloqueios, e a distância de
Manhattan deixa de ser a distância real, então o caminho mais curto deve contornar os
bloqueios. O que mudou em relação à etapa 1:

- as ambulâncias passam a andar por caminhos que desviam dos bloqueios
  (antes andavam em linha reta e geravam infrações);
- a nota usa a distância real até o hospital e o tamanho real do caminho
  até o chamado;
- o hospital de cada ambulância ocupada sai de uma BFS feita no preparo,
  e não mais de uma varredura em Manhattan;
- a tabela hash guarda também se o chamado é grave, e a remoção vai direto
  à árvore certa;
- a ambulância guarda a rota entre turnos e só troca de alvo por um com
  nota maior;
- duas ambulâncias da equipe não disputam mais o mesmo chamado: vence a
  mais próxima pelo caminho real.

As KD-Trees, a lista por prazo e a remoção preguiçosa dos comuns vencidos
continuam como na etapa 1.

## Representar o mapa com bloqueios

Estrutura: grade implícita. Cada célula livre é um vértice do grafo e se
liga às até 4 vizinhas (norte, sul, leste, oeste) dentro do mapa e não
bloqueadas; todo passo custa 1. Só é guardado um slice de bool com uma
posição por célula (índice y * largura + x), marcado no INICIO a partir
dos retângulos de BLOQUEIOS (cantos incluídos).

Custo: marcar os bloqueios é O(células bloqueadas), uma vez. Consultar se
uma célula é livre e calcular seus vizinhos é O(1).

Alternativa descartada: grafo com listas de adjacência. No estresse são 4
milhões de células e até 16 milhões de arestas: um slice por vértice seria
muita memória e milhões de objetos com ponteiros para o coletor de lixo
percorrer, o que já foi a causa dos picos de tempo na etapa 1.

## Achar o hospital mais próximo, pelo caminho real

Estrutura: BFS com várias origens. Todos os hospitais entram na fila ao
mesmo tempo, com distância 0, e a busca se espalha pela grade. Como as
células saem da fila em ordem de distância, cada célula é alcançada
primeiro pelo hospital mais próximo dela. O resultado é um slice de int32
com a distância de cada célula até o hospital mais próximo (-1 para
bloqueios). A fila é um slice com um índice de início, com capacidade
para todas as células, para nunca realocar.

Custo: O(células), uma vez no preparo (medido: cerca de 38 ms no estresse, de
2000 ms disponíveis). Durante o jogo, tudo é O(1):
- a ambulância ocupada anda para o vizinho com distância menor e chega ao
  hospital mais próximo pelo caminho mais curto, sem entrar em bloqueios;
- a parcela "distância do chamado ao hospital" da nota é uma consulta.

A BFS basta (em vez de Dijkstra) porque todos os passos custam 1.

Alternativa descartada: uma BFS por hospital. Daria o mesmo resultado
com até 20 vezes mais trabalho e ainda exigiria comparar os resultados
célula a célula.

## Levar a ambulância livre até o chamado

Estrutura: A* sobre a grade, com a distância de Manhattan como
estimativa do que falta. A busca expande primeiro as células com menor
f = passos andados + estimativa. Como Manhattan nunca é maior que o
caminho real, o primeiro caminho que chega ao chamado é o mais curto. A
fila de prioridade é um heap binário próprio,
e as distâncias, os pais e as marcas de visita ficam em slices do tamanho
do mapa, criados uma vez. Uma marca de geração (o número da busca) evita
limpar esses slices a cada busca. A busca devolve o caminho inteiro.

Custo: proporcional ao caminho e ao contorno dos bloqueios, e não à área
explorada. A busca recebe um limite de passos e descarta qualquer célula
cujo f passe dele, então um chamado inalcançável a tempo é abandonado
cedo. Memória: três slices de 32 bits do tamanho do mapa.

Alternativa descartada: BFS a partir da ambulância até o chamado. Ela se
espalha em todas as direções: para um grave a 80 passos, seriam ~13 mil
células por ambulância e por turno, enquanto o A* vai quase direto ao
alvo.

## Escolher o chamado usando a distância real

Estrutura: a árvore propõe e o A* confere. Para cada árvore (graves e
comuns), a KD-Tree devolve o chamado mais próximo em Manhattan que ainda
não foi descartado, e o A* procura um caminho com o limite daquele
chamado. Se não houver, o candidato é descartado e a árvore propõe o
próximo, até 4 tentativas por árvore. O limite é o menor entre o prazo do
chamado e o tempo que ainda permite entregá-lo no hospital antes do fim
da partida. A nota usa o tamanho real do caminho do A*.

Custo: até 4 buscas na árvore e 4 A* por árvore e por ambulância livre.
Como Manhattan nunca é maior que o caminho real, um candidato que a nota
otimista (com Manhattan) já não supera a melhor encontrada encerra a
procura sem rodar o A*.

Alternativa descartada: escolher só por Manhattan, como na etapa 1. Um
chamado atrás de um muro longo parece perto, e a ambulância gastaria a
viagem num chamado que talvez nem dê tempo de recolher.

## Manter a rota entre turnos

Estrutura: cada ambulância guarda o alvo, as células do caminho e em que
ponto dele está. O avanço só é confirmado quando a posição informada pelo
servidor bate com a célula esperada. A rota é descartada se o alvo foi
recolhido ou venceu, se a ambulância não está onde deveria ou se o
caminho restante não cabe mais no limite. A cada turno, os novos
candidatos são comparados com a rota atual, e ela só é trocada por um
chamado de nota maior.

Custo: seguir a rota é O(1) por turno; buscas novas só quando um
candidato tem chance de superar a nota atual.

Alternativa descartada: refazer o A* para o mesmo alvo a cada turno, que
repetiria a busca sem mudar a decisão. E manter o alvo fixo até chegar,
como numa versão da etapa 1, ignorando chamados melhores que surgem no
caminho (aquela versão fez ~30% menos pontos que o bot ingênuo).

## Evitar que duas ambulâncias da equipe sigam para o mesmo chamado

Estrutura: coordenação em três passos por turno. Cada ambulância livre
propõe uma rota sem saber das outras. Quando várias querem o mesmo
chamado, vence a de menor distância real restante (o id desempata), e os
alvos das vencedoras ficam reservados no turno. As perdedoras refazem o
planejamento com essas reservas entre os chamados descartados.

Custo: comparar as propostas é O(ambulâncias²) (até 100 no estresse), mais
um novo planejamento para cada perdedora.

Alternativa descartada: reservar na ordem em que as ambulâncias são
processadas, como medido na etapa 1. Ali o chamado ficava com a primeira
ambulância do laço, não com a mais próxima, e a reserva só deu +2,7% no
medio e nenhum ganho no estresse.
