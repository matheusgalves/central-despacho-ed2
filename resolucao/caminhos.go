package main

type passoBusca struct {
	celula, distancia, estimativa int
}

type buscaCaminhos struct {
	distancias []int32
	pais       []int32
	marcas     []uint32
	geracao    uint32
	fila       []passoBusca
}

func (b *buscaCaminhos) insere(p passoBusca) {
	b.fila = append(b.fila, p)
	i := len(b.fila) - 1
	for i > 0 {
		pai := (i - 1) / 2
		if !prioridade(p, b.fila[pai]) {
			break
		}
		b.fila[i] = b.fila[pai]
		i = pai
	}
	b.fila[i] = p
}

func prioridade(a, b passoBusca) bool {
	return a.estimativa < b.estimativa ||
		(a.estimativa == b.estimativa && a.distancia > b.distancia)
}

func (b *buscaCaminhos) retira() passoBusca {
	primeiro := b.fila[0]
	ultimo := b.fila[len(b.fila)-1]
	b.fila = b.fila[:len(b.fila)-1]
	if len(b.fila) == 0 {
		return primeiro
	}
	i := 0
	for 2*i+1 < len(b.fila) {
		filho := 2*i + 1
		if filho+1 < len(b.fila) && prioridade(b.fila[filho+1], b.fila[filho]) {
			filho++
		}
		if !prioridade(b.fila[filho], ultimo) {
			break
		}
		b.fila[i] = b.fila[filho]
		i = filho
	}
	b.fila[i] = ultimo
	return primeiro
}

// caminho usa A* e limita a busca aos movimentos disponíveis até o prazo.
// O resultado contém as células após cada movimento, em ordem de execução.
func (b *buscaCaminhos) caminho(origem, destino Ponto, limite int, buffer []int32) ([]int32, bool) {
	if limite < 0 || !dentroDoMapa(origem.X, origem.Y) || !dentroDoMapa(destino.X, destino.Y) {
		return buffer[:0], false
	}
	inicio, fim := celula(origem.X, origem.Y), celula(destino.X, destino.Y)
	if bloqueado[inicio] || bloqueado[fim] || origem.manhattan(destino) > limite {
		return buffer[:0], false
	}
	if len(b.marcas) != len(bloqueado) {
		b.distancias = make([]int32, len(bloqueado))
		b.pais = make([]int32, len(bloqueado))
		b.marcas = make([]uint32, len(bloqueado))
	}
	b.geracao++
	if b.geracao == 0 {
		clear(b.marcas)
		b.geracao = 1
	}
	b.fila = b.fila[:0]
	b.marcas[inicio] = b.geracao
	b.distancias[inicio] = 0
	b.insere(passoBusca{inicio, 0, origem.manhattan(destino)})
	for len(b.fila) > 0 {
		atual := b.retira()
		if atual.distancia != int(b.distancias[atual.celula]) {
			continue
		}
		if atual.celula == fim {
			buffer = buffer[:0]
			for c := fim; c != inicio; c = int(b.pais[c]) {
				buffer = append(buffer, int32(c))
			}
			for i, j := 0, len(buffer)-1; i < j; i, j = i+1, j-1 {
				buffer[i], buffer[j] = buffer[j], buffer[i]
			}
			return buffer, true
		}
		x, y := coordenadas(atual.celula)
		for _, v := range [4]Ponto{{X: x + 1, Y: y}, {X: x - 1, Y: y}, {X: x, Y: y + 1}, {X: x, Y: y - 1}} {
			if !dentroDoMapa(v.X, v.Y) {
				continue
			}
			c := celula(v.X, v.Y)
			d := atual.distancia + 1
			estimativa := d + v.manhattan(destino)
			if bloqueado[c] || estimativa > limite ||
				(b.marcas[c] == b.geracao && d >= int(b.distancias[c])) {
				continue
			}
			b.marcas[c] = b.geracao
			b.distancias[c] = int32(d)
			b.pais[c] = int32(atual.celula)
			b.insere(passoBusca{c, d, estimativa})
		}
	}
	return buffer[:0], false
}

type rotaAmbulancia struct {
	alvo    Chamado
	celulas []int32
	indice  int
	origem  int32
}

var planejador buscaCaminhos
var rotas []rotaAmbulancia
var bufferReavaliacao []int32
var reservasTurno []int
var descartadosBusca []int

// Limita o trabalho extra por categoria e ambulância em cada turno.
const maxTentativasPorCategoria = 4

// A coleta usa pelo menos o turno atual, mesmo já estando na célula.
// O transporte começa no turno seguinte ao recolhimento.
func limiteParaColeta(c Chamado, turno int) int {
	distanciaEntrega := int(distHospital[celula(c.X, c.Y)])
	if distanciaEntrega < 0 {
		return 0
	}
	return min(c.Prazo-turno+1, totalTurnos-turno+1-distanciaEntrega)
}

func proximoAlcancavel(arvore *KDTree, a Ambulancia, turno int, notaMinima float64, alvoAtual int) (*Chamado, []int32) {
	descartadosBusca = append(descartadosBusca[:0], reservasTurno...)
	for tentativa := 0; tentativa < maxTentativasPorCategoria; tentativa++ {
		c := arvore.buscaSemDescartados(a.ponto(), turno, descartadosBusca)
		if c == nil || c.ID == alvoAtual {
			return nil, nil
		}
		descartadosBusca = append(descartadosBusca, c.ID)
		limite := limiteParaColeta(*c, turno)
		if limite < 1 {
			continue
		}
		// Não estende a busca por nota: a tentativa seguinte só ocorre
		// quando o trajeto real é inviável.
		if taxaDaRota(*c, a.ponto().manhattan(c.ponto())) <= notaMinima {
			return nil, nil
		}
		caminho, ok := planejador.caminho(a.ponto(), c.ponto(), limite, bufferReavaliacao)
		bufferReavaliacao = caminho
		if ok {
			return c, caminho
		}
	}
	return nil, nil
}

func taxaDaRota(c Chamado, movimentos int) float64 {
	return float64(c.Valor) / float64(movimentos+int(distHospital[celula(c.X, c.Y)])+1)
}

func movimentoParaChamado(a Ambulancia, turno int) string {
	rota := &rotas[a.ID]
	posicao := int32(celula(a.X, a.Y))
	// Só confirma o passo após receber a posição real do servidor.
	if rota.alvo.ID != 0 && rota.indice < len(rota.celulas) && posicao == rota.celulas[rota.indice] {
		rota.indice++
		rota.origem = posicao
	}
	existe := chamadosPorID.m() != 0 && chamadosPorID.ocupada[chamadosPorID.posicao(rota.alvo.ID)]
	if rota.alvo.ID == 0 || !existe || rota.origem != posicao ||
		max(1, len(rota.celulas)-rota.indice) > limiteParaColeta(rota.alvo, turno) {
		rota.alvo = Chamado{}
		rota.indice = 0
		rota.celulas = rota.celulas[:0]
		rota.origem = posicao
	}

	limiteTroca := -1.0
	if rota.alvo.ID != 0 {
		limiteTroca = taxaDaRota(rota.alvo, len(rota.celulas)-rota.indice)
	}
	melhorNota := limiteTroca
	for _, arvore := range [2]*KDTree{&chamadosGraves, &chamadosComuns} {
		c, caminho := proximoAlcancavel(arvore, a, turno, melhorNota, rota.alvo.ID)
		if c == nil {
			continue
		}
		nota := taxaDaRota(*c, len(caminho))
		if nota > melhorNota {
			melhorNota = nota
			rota.alvo = *c
			rota.celulas = append(rota.celulas[:0], caminho...)
			rota.indice = 0
			rota.origem = posicao
		}
	}
	if rota.alvo.ID == 0 || rota.indice == len(rota.celulas) {
		return "P"
	}
	x, y := coordenadas(int(rota.celulas[rota.indice]))
	return direcao(a.X, a.Y, x, y)
}
