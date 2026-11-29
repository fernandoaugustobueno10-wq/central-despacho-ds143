package main

import "fmt"

const (
	limiteExpansoesRota  = 6000
	limiteExpansoesTurno = 90000
	tentativasPorViatura = 3
)

type caminhoAmbulancia struct {
	alvoID  int
	x, y    int
	passos  []byte
	proximo int
	ativo   bool
}

var rotasPorAmbulancia []caminhoAmbulancia

func moverAteChamado(a Ambulancia, c Chamado, turno int) (string, bool) {
	if navegador == nil {
		return direcao(a.X, a.Y, c.X, c.Y), true
	}

	rota := &rotasPorAmbulancia[a.ID]
	if !rota.ativo || rota.alvoID != c.ID || rota.x != a.X || rota.y != a.Y {
		passos, achou := navegador.caminho(a.X, a.Y, c.X, c.Y, limiteExpansoesRota)
		if !achou || turno+len(passos) > c.Prazo ||
			(totalTurnos > 0 && turno+len(passos)+distanciaHospital(c.X, c.Y) > totalTurnos) {
			*rota = caminhoAmbulancia{}
			return "P", false
		}

		*rota = caminhoAmbulancia{
			alvoID: c.ID,
			x:      a.X,
			y:      a.Y,
			passos: passos,
			ativo:  true,
		}
	}

	if rota.proximo >= len(rota.passos) {
		return "P", true
	}

	passo := rota.passos[rota.proximo]
	proximoX, proximoY := a.X, a.Y

	switch passo {
	case 'N':
		proximoY--
	case 'S':
		proximoY++
	case 'L':
		proximoX++
	case 'O':
		proximoX--
	default:
		*rota = caminhoAmbulancia{}
		return "P", false
	}

	if !navegador.livre(proximoX, proximoY) {
		*rota = caminhoAmbulancia{}
		return "P", false
	}

	rota.x, rota.y = proximoX, proximoY
	rota.proximo++
	return string(passo), true
}

func jogarTurno(turno int, ambulancias []Ambulancia) {
	if navegador != nil {
		jogarTurnoComBloqueios(turno, ambulancias)
		return
	}

	reservados := make([]int, 0, len(ambulancias))

	for _, a := range ambulancias {
		if a.ID >= len(alvosPorAmbulancia) {
			anteriores := alvosPorAmbulancia
			alvosPorAmbulancia = make([]int, a.ID+1)
			copy(alvosPorAmbulancia, anteriores)
		}
	}

	for _, a := range ambulancias {
		if !a.Livre {
			alvosPorAmbulancia[a.ID] = 0
			continue
		}

		alvoAtual := alvosPorAmbulancia[a.ID] - 1
		melhor := selecionarChamado(a, turno, reservados, alvoAtual)

		if melhor == -1 {
			alvosPorAmbulancia[a.ID] = 0
			continue
		}

		id := chamados[melhor].ID
		alvosPorAmbulancia[a.ID] = id + 1
		reservados = append(reservados, id)
	}

	for _, a := range ambulancias {
		mov := "P"

		if a.Livre {
			id := alvosPorAmbulancia[a.ID] - 1

			if id >= 0 {
				if indice, existe := tabelaChamados.Buscar(id); existe {
					c := chamados[indice]
					mov = direcao(a.X, a.Y, c.X, c.Y)
				}
			}
		} else if len(hospitais) > 0 {
			melhor := 0

			for i, h := range hospitais {
				if distancia(a.X, a.Y, h.X, h.Y) <
					distancia(a.X, a.Y, hospitais[melhor].X, hospitais[melhor].Y) {
					melhor = i
				}
			}

			mov = direcao(
				a.X,
				a.Y,
				hospitais[melhor].X,
				hospitais[melhor].Y,
			)
		}

		fmt.Fprintln(escritor, a.ID, mov)
	}

	fmt.Fprintln(escritor, "FIM")
	escritor.Flush()
}

func jogarTurnoComBloqueios(turno int, ambulancias []Ambulancia) {
	navegador.restanteTurno = limiteExpansoesTurno
	reservados := make([]int, 0, len(ambulancias))

	for _, a := range ambulancias {
		if a.ID >= len(alvosPorAmbulancia) {
			novos := make([]int, a.ID+1)
			copy(novos, alvosPorAmbulancia)
			alvosPorAmbulancia = novos
		}
		if a.ID >= len(rotasPorAmbulancia) {
			novas := make([]caminhoAmbulancia, a.ID+1)
			copy(novas, rotasPorAmbulancia)
			rotasPorAmbulancia = novas
		}
	}

	for _, a := range ambulancias {
		mov := "P"

		if !a.Livre {
			alvosPorAmbulancia[a.ID] = 0
			rotasPorAmbulancia[a.ID] = caminhoAmbulancia{}
			mov = navegador.rumoHospital(a.X, a.Y)
		} else {
			alvoAtual := alvosPorAmbulancia[a.ID] - 1
			rejeitados := append([]int(nil), reservados...)
			atribuido := false

			for tentativa := 0; tentativa < tentativasPorViatura; tentativa++ {
				melhor := selecionarChamado(a, turno, rejeitados, alvoAtual)
				if melhor < 0 {
					break
				}

				chamado := chamados[melhor]
				passo, valido := moverAteChamado(a, chamado, turno)
				if valido {
					mov = passo
					alvosPorAmbulancia[a.ID] = chamado.ID + 1
					reservados = append(reservados, chamado.ID)
					atribuido = true
					break
				}

				rejeitados = append(rejeitados, chamado.ID)
				alvoAtual = -1
			}

			if !atribuido {
				alvosPorAmbulancia[a.ID] = 0
				rotasPorAmbulancia[a.ID] = caminhoAmbulancia{}
			}
		}

		fmt.Fprintln(escritor, a.ID, mov)
	}

	fmt.Fprintln(escritor, "FIM")
	escritor.Flush()
}
