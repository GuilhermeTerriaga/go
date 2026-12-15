package formas

import (
	"fmt"
	"math"
)

// Interface Forma
type Forma interface {
	Area() float64
}

// tyipo Retangulo
type Retangulo struct {
	Altura  float64
	Largura float64
}

// tipo Circulo
type Circulo struct {
	Raio float64
}

// método do Retangulo para calcular Area()
func (r Retangulo) Area() float64 {
	return r.Altura * r.Largura
}

// método do Circulo para calcular Area()
func (c Circulo) Area() float64 {
	return (c.Raio * c.Raio) * math.Pi
}

// funcao que recebe uma forma generica e escreve a Area
func EscreverArea(f Forma) {
	fmt.Printf("A area da Forma é %0.2f\n", f.Area())
}

func main() {
	r := Retangulo{10, 5}
	EscreverArea(r)

	c := Circulo{10}
	EscreverArea(c)
}
