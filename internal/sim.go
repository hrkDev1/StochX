package internal

import "math"

type SimModel int

const (
	ModelGBM SimModel = iota
	ModelBootstrap
	ModelMerton
	ModelHeston
)

type HestonPar struct {
	V0    float64
	Theta float64
	Kappa float64
	Xi    float64
	Rho   float64
}

func Defpar(dvol float64) HestonPar {
	v := dvol * dvol
	return HestonPar{
		V0:    v,
		Theta: v,
		Kappa: 2.0 / 252.0,
		Xi:    0.30 / math.Sqrt(252.0),
		Rho:   -0.65,
	}
}
