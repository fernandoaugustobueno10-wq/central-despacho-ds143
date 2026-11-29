package main

import (
	"bufio"
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func prepararDespachoComObstaculos(t *testing.T) {
	t.Helper()
	prepararTeste("")
	hospitais = []Hospital{{X: 6, Y: 0}}
	gridEspacial = novoGridEspacial(7, 5)
	navegador = novoNavegador(7, 5, [][4]int{{3, 0, 3, 3}}, hospitais)
	gridEspacial.distanciasHospital = navegador.distHospital
	alvosPorAmbulancia = nil
	rotasPorAmbulancia = nil
	totalTurnos = 100

	t.Cleanup(func() {
		navegador = nil
		alvosPorAmbulancia = nil
		rotasPorAmbulancia = nil
		totalTurnos = 0
	})
}

func prepararEscritorTeste() *bytes.Buffer {
	var saida bytes.Buffer
	escritor = bufio.NewWriter(&saida)
	return &saida
}

func movimentoDaResposta(t *testing.T, resposta string) string {
	t.Helper()
	var id int
	var mov string
	if _, err := fmt.Sscanf(resposta, "%d %s", &id, &mov); err != nil || id != 0 {
		t.Fatalf("resposta invalida: %q", resposta)
	}
	if !strings.HasSuffix(resposta, "FIM\n") {
		t.Fatalf("resposta sem fim: %q", resposta)
	}
	return mov
}

func aplicarMovimento(t *testing.T, n *Navegador, x, y int, mov string) (int, int) {
	t.Helper()
	switch mov {
	case "N":
		y--
	case "S":
		y++
	case "L":
		x++
	case "O":
		x--
	case "P":
		return x, y
	default:
		t.Fatalf("direcao desconhecida: %q", mov)
	}
	if !n.livre(x, y) {
		t.Fatalf("ambulancia entrou em bloqueio (%d, %d)", x, y)
	}
	return x, y
}

func TestDespachoLivreContornaParede(t *testing.T) {
	prepararDespachoComObstaculos(t)
	adicionarChamado(Chamado{ID: 101, X: 6, Y: 0, Valor: 100, Prazo: 50})

	x, y := 0, 0
	for turno := 1; turno <= 14; turno++ {
		saida := prepararEscritorTeste()
		jogarTurno(turno, []Ambulancia{{ID: 0, X: x, Y: y, Livre: true}})
		mov := movimentoDaResposta(t, saida.String())
		if mov == "P" {
			t.Fatalf("ambulancia parou no turno %d, antes do chamado", turno)
		}
		x, y = aplicarMovimento(t, navegador, x, y, mov)
	}

	if x != 6 || y != 0 {
		t.Fatalf("destino final incorreto: (%d, %d)", x, y)
	}
}

func TestDespachoOcupadaSegueHospitalSemCruzarBloqueio(t *testing.T) {
	prepararDespachoComObstaculos(t)

	x, y := 0, 0
	for turno := 1; turno <= 14; turno++ {
		saida := prepararEscritorTeste()
		jogarTurno(turno, []Ambulancia{{ID: 0, X: x, Y: y, Livre: false}})
		mov := movimentoDaResposta(t, saida.String())
		if mov == "P" {
			t.Fatalf("ambulancia parou no turno %d, antes do hospital", turno)
		}
		x, y = aplicarMovimento(t, navegador, x, y, mov)
	}

	if x != 6 || y != 0 {
		t.Fatalf("hospital nao alcancado: (%d, %d)", x, y)
	}
}

func TestDespachoRejeitaChamadoComPrazoImpossivel(t *testing.T) {
	prepararDespachoComObstaculos(t)
	adicionarChamado(Chamado{ID: 101, X: 6, Y: 0, Valor: 100, Prazo: 5})

	saida := prepararEscritorTeste()
	jogarTurno(1, []Ambulancia{{ID: 0, X: 0, Y: 0, Livre: true}})
	if mov := movimentoDaResposta(t, saida.String()); mov != "P" {
		t.Fatalf("nao deveria seguir chamado inviavel; movimento: %q", mov)
	}
}
