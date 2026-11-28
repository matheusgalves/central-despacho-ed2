package main

var perdeuDisputa []bool

// coordenarAlvos primeiro deixa cada ambulância propor uma rota.
// Em disputas, vence a menor distância real restante; o ID desempata.
// As perdedoras replanejam com os alvos vencedores reservados.
func coordenarAlvos(turno int, ambulancias []Ambulancia) {
	reservasTurno = reservasTurno[:0]
	if len(perdeuDisputa) != len(rotas) {
		perdeuDisputa = make([]bool, len(rotas))
	}
	clear(perdeuDisputa)
	for _, a := range ambulancias {
		if a.Livre {
			planejarRota(a, turno)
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
		} else {
			perdeuDisputa[a.ID] = true
		}
	}

	// Só modifica as propostas depois de identificar todos os vencedores.
	for _, a := range ambulancias {
		rota := &rotas[a.ID]
		if !perdeuDisputa[a.ID] {
			continue
		}
		rota.alvo = Chamado{}
		rota.celulas = rota.celulas[:0]
		rota.indice = 0
	}
	for _, a := range ambulancias {
		if !perdeuDisputa[a.ID] {
			continue
		}
		planejarRota(a, turno)
		if id := rotas[a.ID].alvo.ID; id != 0 {
			reservasTurno = append(reservasTurno, id)
		}
	}
}
