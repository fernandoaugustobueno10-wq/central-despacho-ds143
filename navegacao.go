package main

const distanciaInfinita uint16 = 65535

type Navegador struct {
	largura, altura int
	bloqueado       []bool
	distHospital    []uint16
	passoHospital   []byte
	marca           []uint32
	custo           []uint16
	passoAnterior   []byte
	geracao         uint32
	restanteTurno   int
	fila            []noAEstrela
}

type noAEstrela struct {
	indice int32
	custo  uint16
	prior  int
}

func novoNavegador(largura, altura int, retangulos [][4]int, hospitais []Hospital) *Navegador {
	n := largura * altura
	nav := &Navegador{
		largura:       largura,
		altura:        altura,
		bloqueado:     make([]bool, n),
		distHospital:  make([]uint16, n),
		passoHospital: make([]byte, n),
		marca:         make([]uint32, n),
		custo:         make([]uint16, n),
		passoAnterior: make([]byte, n),
		restanteTurno: 1 << 30,
	}

	for _, r := range retangulos {
		x1, y1, x2, y2 := r[0], r[1], r[2], r[3]
		if x1 < 0 {
			x1 = 0
		}
		if y1 < 0 {
			y1 = 0
		}
		if x2 >= largura {
			x2 = largura - 1
		}
		if y2 >= altura {
			y2 = altura - 1
		}
		for y := y1; y <= y2; y++ {
			for x := x1; x <= x2; x++ {
				nav.bloqueado[y*largura+x] = true
			}
		}
	}

	for i := range nav.distHospital {
		nav.distHospital[i] = distanciaInfinita
	}

	fila := make([]int32, 0, n)
	for _, h := range hospitais {
		if !nav.livre(h.X, h.Y) {
			continue
		}
		i := h.Y*largura + h.X
		if nav.distHospital[i] != 0 {
			nav.distHospital[i] = 0
			fila = append(fila, int32(i))
		}
	}

	for inicio := 0; inicio < len(fila); inicio++ {
		i := int(fila[inicio])
		x, y := i%largura, i/largura
		d := nav.distHospital[i] + 1

		if d == distanciaInfinita {
			continue
		}
		if x > 0 {
			nav.visitarHospital(i-1, d, 'L', &fila)
		}
		if x+1 < largura {
			nav.visitarHospital(i+1, d, 'O', &fila)
		}
		if y > 0 {
			nav.visitarHospital(i-largura, d, 'S', &fila)
		}
		if y+1 < altura {
			nav.visitarHospital(i+largura, d, 'N', &fila)
		}
	}
	return nav
}

func (n *Navegador) livre(x, y int) bool {
	return x >= 0 &&
		y >= 0 &&
		x < n.largura &&
		y < n.altura &&
		!n.bloqueado[y*n.largura+x]
}

func (n *Navegador) visitarHospital(i int, d uint16, direcao byte, fila *[]int32) {
	if n.bloqueado[i] || n.distHospital[i] != distanciaInfinita {
		return
	}
	n.distHospital[i] = d
	n.passoHospital[i] = direcao
	*fila = append(*fila, int32(i))
}

func (n *Navegador) rumoHospital(x, y int) string {
	if !n.livre(x, y) {
		return "P"
	}
	passo := n.passoHospital[y*n.largura+x]
	if passo == 0 {
		return "P"
	}
	return string(passo)
}

func (n *Navegador) inserirFila(no noAEstrela) {
	i := len(n.fila)
	n.fila = append(n.fila, no)
	for i > 0 {
		pai := (i - 1) / 2
		if !prioridadeMenor(no, n.fila[pai]) {
			break
		}
		n.fila[i] = n.fila[pai]
		i = pai
	}
	n.fila[i] = no
}

func prioridadeMenor(a, b noAEstrela) bool {
	if a.prior != b.prior {
		return a.prior < b.prior
	}
	return a.custo > b.custo
}

func (n *Navegador) retirarFila() noAEstrela {
	primeiro := n.fila[0]
	ultimo := n.fila[len(n.fila)-1]
	n.fila = n.fila[:len(n.fila)-1]

	if len(n.fila) == 0 {
		return primeiro
	}

	i := 0
	for {
		filho := i*2 + 1
		if filho >= len(n.fila) {
			break
		}
		if filho+1 < len(n.fila) &&
			prioridadeMenor(n.fila[filho+1], n.fila[filho]) {
			filho++
		}
		if !prioridadeMenor(n.fila[filho], ultimo) {
			break
		}
		n.fila[i] = n.fila[filho]
		i = filho
	}
	n.fila[i] = ultimo
	return primeiro
}

func (n *Navegador) caminho(x1, y1, x2, y2, limite int) ([]byte, bool) {
	if !n.livre(x1, y1) || !n.livre(x2, y2) {
		return nil, false
	}
	if x1 == x2 && y1 == y2 {
		return []byte{}, true
	}

	n.geracao++
	if n.geracao == 0 {
		clear(n.marca)
		n.geracao = 1
	}

	n.fila = n.fila[:0]
	origem := y1*n.largura + x1
	destino := y2*n.largura + x2
	n.marca[origem] = n.geracao
	n.custo[origem] = 0

	n.inserirFila(noAEstrela{
		int32(origem),
		0,
		distancia(x1, y1, x2, y2),
	})

	expandidos := 0

	for len(n.fila) > 0 &&
		expandidos < limite &&
		n.restanteTurno > 0 {

		atual := n.retirarFila()
		i := int(atual.indice)

		if atual.custo != n.custo[i] {
			continue
		}

		if i == destino {
			passos := make([]byte, 0, int(atual.custo))
			for i != origem {
				mov := n.passoAnterior[i]
				passos = append(passos, mov)

				switch mov {
				case 'N':
					i += n.largura
				case 'S':
					i -= n.largura
				case 'L':
					i--
				case 'O':
					i++
				}
			}

			for a, b := 0, len(passos)-1; a < b; a, b = a+1, b-1 {
				passos[a], passos[b] = passos[b], passos[a]
			}
			return passos, true
		}

		expandidos++
		n.restanteTurno--

		x, y := i%n.largura, i/n.largura

		if x > 0 {
			n.visitarRota(i-1, atual.custo+1, 'O', x-1, y, x2, y2)
		}
		if x+1 < n.largura {
			n.visitarRota(i+1, atual.custo+1, 'L', x+1, y, x2, y2)
		}
		if y > 0 {
			n.visitarRota(i-n.largura, atual.custo+1, 'N', x, y-1, x2, y2)
		}
		if y+1 < n.altura {
			n.visitarRota(i+n.largura, atual.custo+1, 'S', x, y+1, x2, y2)
		}
	}

	return nil, false
}

func (n *Navegador) visitarRota(i int, custo uint16, passo byte, x, y, tx, ty int) {
	if n.bloqueado[i] || custo == distanciaInfinita {
		return
	}
	if n.marca[i] == n.geracao && n.custo[i] <= custo {
		return
	}

	n.marca[i] = n.geracao
	n.custo[i] = custo
	n.passoAnterior[i] = passo

	n.inserirFila(noAEstrela{
		int32(i),
		custo,
		int(custo) + distancia(x, y, tx, ty),
	})
}
