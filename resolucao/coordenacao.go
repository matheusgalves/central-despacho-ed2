package main

// coordenarAlvos primeiro deixa cada ambulância propor uma rota.
// Em disputas, vence a menor distância real restante; o ID desempata.
// As perdedoras replanejam com os alvos vencedores reservados.
func coordenarAlvos(turno int, ambulancias []Ambulancia) {
	reservasTurno = reservasTurno[:0]
	for _, a := range ambulancias {
		if a.Livre {
			movimentoParaChamado(a, turno)
		}
	}

	for _, a := range ambulancias {
		rota := &rotas[a.ID]
		if !a.Livre || rota.alvo.ID == 0 {
			continue
		}
		vencedor := a.ID
		menorDistancia := len(rota.celulas) - rota.indice
		for _, outra := range ambulancias {
			r := &rotas[outra.ID]
			if !outra.Livre || r.alvo.ID != rota.alvo.ID {
				continue
			}
			distancia := len(r.celulas) - r.indice
			if distancia < menorDistancia || distancia == menorDistancia && outra.ID < vencedor {
				vencedor = outra.ID
				menorDistancia = distancia
			}
		}
		if vencedor == a.ID {
			reservasTurno = append(reservasTurno, rota.alvo.ID)
		}
	}

	// Só modifica as propostas depois de identificar todos os vencedores.
	for _, a := range ambulancias {
		rota := &rotas[a.ID]
		if !a.Livre || rota.alvo.ID == 0 {
			continue
		}
		for _, outra := range ambulancias {
			r := &rotas[outra.ID]
			if !outra.Livre || outra.ID == a.ID || r.alvo.ID != rota.alvo.ID {
				continue
			}
			distancia := len(r.celulas) - r.indice
			atual := len(rota.celulas) - rota.indice
			if distancia < atual || distancia == atual && outra.ID < a.ID {
				rota.alvo = Chamado{}
				rota.celulas = rota.celulas[:0]
				rota.indice = 0
				break
			}
		}
	}
	for _, a := range ambulancias {
		if !a.Livre || rotas[a.ID].alvo.ID != 0 {
			continue
		}
		movimentoParaChamado(a, turno)
		if id := rotas[a.ID].alvo.ID; id != 0 {
			reservasTurno = append(reservasTurno, id)
		}
	}
}
