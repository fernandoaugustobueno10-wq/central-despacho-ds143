package main

import "testing"

func TestLerInicioComBloqueios(t *testing.T) {
	entrada := `INICIO 7 5 30 100 2000 0 1
HOSPITAIS 1
6 0
AMBULANCIAS 1
0 0 0
BLOQUEIOS 1
3 0 3 3
FIM
`

	prepararTeste(entrada)
	lerInicio()

	if navegador == nil {
		t.Fatal("navegador nao foi inicializado")
	}

	if navegador.livre(3, 2) {
		t.Fatal("bloqueio nao foi registrado")
	}

	if got := gridEspacial.distanciasHospital[0]; got != 14 {
		t.Fatalf(
			"distancia de 0,0 ao hospital: esperada 14, obtida %d",
			got,
		)
	}

	if got := navegador.distHospital[3*7+3]; got != distanciaInfinita {
		t.Fatalf(
			"celula bloqueada deveria ter distancia infinita; obtida %d",
			got,
		)
	}
}

func TestLerInicioSemBloqueiosPreservaEtapaUm(t *testing.T) {
	entrada := `INICIO 7 5 30 100 2000 0 1
HOSPITAIS 1
6 0
AMBULANCIAS 1
0 0 0
BLOQUEIOS 0
FIM
`

	prepararTeste(entrada)
	lerInicio()

	if navegador != nil {
		t.Fatal("navegador com obstaculos deveria estar desativado")
	}

	if got := gridEspacial.distanciasHospital[0]; got != 6 {
		t.Fatalf(
			"distancia Manhattan esperada 6; obtida %d",
			got,
		)
	}
}
