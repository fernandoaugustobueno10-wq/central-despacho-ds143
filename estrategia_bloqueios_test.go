package main

import "testing"

func TestEstimativaComBloqueioDetectaPrazoInviavel(t *testing.T) {
	prepararTeste("")
	t.Cleanup(func() {
		navegador = nil
		totalTurnos = 0
	})

	hospitais = []Hospital{{X: 6, Y: 0}}
	gridEspacial = novoGridEspacial(7, 5)
	navegador = novoNavegador(7, 5, [][4]int{{3, 0, 3, 3}}, hospitais)
	gridEspacial.distanciasHospital = navegador.distHospital
	totalTurnos = 100

	a := Ambulancia{ID: 0, X: 0, Y: 0, Livre: true}
	c := Chamado{ID: 101, X: 5, Y: 0, Valor: 100, Prazo: 10}

	if got := distancia(a.X, a.Y, c.X, c.Y); got != 5 {
		t.Fatalf("Manhattan esperada 5, obtida %d", got)
	}
	if got := estimativaMinimaAteChamado(a, c); got != 13 {
		t.Fatalf("limite inferior esperado 13, obtido %d", got)
	}
	if got := pontuacaoChamado(a, c, 1, -1); got != -1 {
		t.Fatalf("chamado inviavel deveria ser descartado, pontuacao %d", got)
	}
}

func TestSelecaoPrefereChamadoViavelComObstaculos(t *testing.T) {
	prepararTeste("")
	t.Cleanup(func() {
		navegador = nil
		totalTurnos = 0
	})

	hospitais = []Hospital{{X: 6, Y: 0}}
	gridEspacial = novoGridEspacial(7, 5)
	navegador = novoNavegador(7, 5, [][4]int{{3, 0, 3, 3}}, hospitais)
	gridEspacial.distanciasHospital = navegador.distHospital
	totalTurnos = 100

	adicionarChamado(Chamado{ID: 101, X: 5, Y: 0, Valor: 100, Prazo: 10})
	adicionarChamado(Chamado{ID: 102, X: 0, Y: 1, Valor: 10, Prazo: 30})

	a := Ambulancia{ID: 0, X: 0, Y: 0, Livre: true}
	indice := selecionarChamado(a, 1, nil, -1)
	if indice < 0 || chamados[indice].ID != 102 {
		t.Fatalf("deveria selecionar o chamado 102, indice obtido %d", indice)
	}
}

func TestEstimativaPreservaManhattanSemBloqueios(t *testing.T) {
	prepararTeste("")
	t.Cleanup(func() {
		navegador = nil
		totalTurnos = 0
	})

	navegador = nil
	totalTurnos = 0
	a := Ambulancia{ID: 0, X: 0, Y: 0, Livre: true}
	c := Chamado{ID: 103, X: 5, Y: 0, Valor: 20, Prazo: 6}

	if got := estimativaMinimaAteChamado(a, c); got != 5 {
		t.Fatalf("Manhattan esperada 5, obtida %d", got)
	}
	if got := pontuacaoChamado(a, c, 1, -1); got <= 0 {
		t.Fatalf("chamado valido indevidamente descartado, pontuacao %d", got)
	}
}

func TestEstimativaRejeitaCelulaInalcancavel(t *testing.T) {
	prepararTeste("")
	t.Cleanup(func() {
		navegador = nil
		totalTurnos = 0
	})

	hospitais = []Hospital{{X: 0, Y: 0}}
	gridEspacial = novoGridEspacial(7, 5)
	navegador = novoNavegador(7, 5, [][4]int{{3, 0, 3, 4}}, hospitais)
	gridEspacial.distanciasHospital = navegador.distHospital
	totalTurnos = 100

	a := Ambulancia{ID: 0, X: 0, Y: 0, Livre: true}
	c := Chamado{ID: 104, X: 6, Y: 0, Valor: 100, Prazo: 30}
	if got := pontuacaoChamado(a, c, 1, -1); got != -1 {
		t.Fatalf("chamado sem acesso ao hospital deveria ser rejeitado, pontuacao %d", got)
	}
}
