package main

func main() {
	configurarEntradaSaida()

	lerInicio()
	enviarPronto()

	for {
		turno, ambulancias, ok := lerTurno()

		if !ok {
			return // fim da partida
		}

		jogarTurno(turno, ambulancias)
	}
}
