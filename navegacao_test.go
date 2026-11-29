package main

import "testing"

func TestRotaContornaBloqueio(t *testing.T) {
	nav := novoNavegador(
		7,
		5,
		[][4]int{{3, 0, 3, 3}},
		[]Hospital{{X: 6, Y: 0}},
	)

	if nav.livre(3, 2) {
		t.Fatal("a parede precisa estar bloqueada")
	}

	if got := nav.distHospital[0]; got != 14 {
		t.Fatalf(
			"distancia correta ao hospital: 14; obtida: %d",
			got,
		)
	}

	passos, ok := nav.caminho(0, 0, 6, 0, 1000)
	if !ok || len(passos) != 14 {
		t.Fatalf(
			"rota esperada de 14 passos; achada=%v, passos=%d",
			ok,
			len(passos),
		)
	}

	x, y := 0, 0

	for _, passo := range passos {
		switch passo {
		case 'N':
			y--
		case 'S':
			y++
		case 'L':
			x++
		case 'O':
			x--
		default:
			t.Fatalf("movimento invalido %q", passo)
		}

		if !nav.livre(x, y) {
			t.Fatalf(
				"rota entrou em bloqueio (%d, %d)",
				x,
				y,
			)
		}
	}

	if x != 6 || y != 0 {
		t.Fatalf("destino incorreto (%d,%d)", x, y)
	}
}

func TestRumoHospitalReduzDistancia(t *testing.T) {
	nav := novoNavegador(
		7,
		5,
		[][4]int{{3, 0, 3, 3}},
		[]Hospital{{X: 6, Y: 0}},
	)

	x, y := 0, 0

	for i := 14; i > 0; i-- {
		if nav.distHospital[y*7+x] != uint16(i) {
			t.Fatalf(
				"distancia incorreta apos %d movimentos",
				14-i,
			)
		}

		switch nav.rumoHospital(x, y) {
		case "N":
			y--
		case "S":
			y++
		case "L":
			x++
		case "O":
			x--
		default:
			t.Fatal("ambulancia parada antes do hospital")
		}

		if !nav.livre(x, y) {
			t.Fatal("trajeto do hospital cruza bloqueio")
		}
	}

	if x != 6 || y != 0 || nav.rumoHospital(x, y) != "P" {
		t.Fatal("ambulancia nao chegou ao hospital")
	}
}

func TestBuscaReaproveitada(t *testing.T) {
	nav := novoNavegador(
		12,
		12,
		[][4]int{{4, 1, 6, 8}},
		[]Hospital{{X: 0, Y: 0}},
	)

	for i := 0; i < 10; i++ {
		passos, ok := nav.caminho(0, 0, 11, 11, 5000)

		if !ok || len(passos) != 22 {
			t.Fatalf(
				"caminho %d: %v, %d",
				i,
				ok,
				len(passos),
			)
		}
	}
}
