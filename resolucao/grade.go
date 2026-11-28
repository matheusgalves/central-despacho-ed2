package main

var (
	largura, altura int
	bloqueado       []bool
	distHospital    []int32
)

func celula(x, y int) int {
	return y*largura + x
}

func coordenadas(c int) (int, int) {
	return c % largura, c / largura
}

func dentroDoMapa(x, y int) bool {
	return x >= 0 && y >= 0 && x < largura && y < altura
}

func iniciarGrade(l, a int) {
	largura, altura = l, a
	bloqueado = make([]bool, largura*altura)
}

func marcarBloqueio(x1, y1, x2, y2 int) {
	for y := y1; y <= y2; y++ {
		for x := x1; x <= x2; x++ {
			bloqueado[celula(x, y)] = true
		}
	}
}

func bfsHospitais() []int32 {
	n := largura * altura
	dist := make([]int32, n)
	for i := range dist {
		dist[i] = -1
	}

	fila := make([]int32, 0, n)
	for _, h := range hospitais {
		c := celula(h.X, h.Y)
		if dist[c] == -1 {
			dist[c] = 0
			fila = append(fila, int32(c))
		}
	}

	for inicio := 0; inicio < len(fila); inicio++ {
		c := int(fila[inicio])
		x, y := coordenadas(c)
		vizinhos := [4][2]int{{x + 1, y}, {x - 1, y}, {x, y + 1}, {x, y - 1}}
		for _, v := range vizinhos {
			if !dentroDoMapa(v[0], v[1]) {
				continue
			}
			vc := celula(v[0], v[1])
			if bloqueado[vc] || dist[vc] != -1 {
				continue
			}
			dist[vc] = dist[c] + 1
			fila = append(fila, int32(vc))
		}
	}

	return dist
}
