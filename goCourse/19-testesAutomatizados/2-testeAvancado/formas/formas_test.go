package formas

import (
	"math"
	"testing"
)

func TestArea(t *testing.T) {
	t.Run("retangulo", func(t *testing.T) {
		r := Retangulo{1, 2}
		areaEsperada := float64(2)
		areaRecebida := r.Area()
		if areaEsperada != areaRecebida {
			t.Errorf(
				"Area recebida %f é diferente da area esperada %f",
				areaRecebida,
				areaEsperada,
			) //pode ser usado tambem t.Fatalf ->> faz com que o teste pare no erro.
		}
	})
	t.Run("circulo", func(t *testing.T) {
		c := Circulo{10}
		areaEsperada := float64(math.Pi * 100)
		areaRecebida := c.Area()
		if areaEsperada != areaRecebida {
			t.Errorf("Area recebida %f é diferente da area esperada %f", areaRecebida, areaEsperada)
		}
	})
}

type cenarioDeTeste struct {
	altura       float64
	largura      float64
	areaEsperada float64
}

func TestAreaComCenario(t *testing.T) {
	t.Parallel()
	cenarioDeTesteRetangulo := []cenarioDeTeste{
		{10, 20, 200},
		{1, 2, 2},
		{2, 3, 6},
		{0, 0, 0},
	}

	for _, cenario := range cenarioDeTesteRetangulo {
		retangulo := Retangulo{cenario.altura, cenario.largura}
		areaRecebida := retangulo.Area()
		if cenario.areaEsperada != areaRecebida {
			t.Errorf(
				"A area recebida %f é diferente da area esperada %f",
				areaRecebida,
				cenario.areaEsperada,
			)
		}
	}
}
