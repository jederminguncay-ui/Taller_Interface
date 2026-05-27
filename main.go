package main

import (
	"errors"
	"fmt"
)

type InformacionProducto interface {

	MostrarInfo() string
}

type ProductoBase struct {

	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}
func (p ProductoBase) MostrarInfo() string {

	return fmt.Sprintf(
		"ID: %d | Nombre: %s | Precio: %2f | Cantidad: %d",

		p.Nombre,
		p.Precio,
		p.Cantidad,
	)
}

	ProductoBase
	GarantiaMeses int
}

func (e Electronico) MostrarInfo() string {
	return fmt.Sprintf(
		"%s | Garantia: %d meses",	
		e.ProductoBase.MostrarInfo(),
		e.GarantiaMeses,
	)
}
func NuevoProductoElectronico(

	id int,
	nombre string,
	precio float64,
	cantidad int,
	garantia int,

) (Electronico, error) {

	if nombre == "" {
		return Electronico{}, errors.New("el nombre no puede estar vacio")
	}

	if precio <= 0 {
		return Electronico{}, errors.New("el precio debe ser mayor a 0")
	}

	if cantidad < 0 {
		return Electronico{}, errors.New("la cantidad no puede ser negativa")
	}

	producto := Electronico{
		ProductoBase: ProductoBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cantidad,
		},
		GarantiaMeses: garantia,
	}

	return producto, nil
}

type Alimento struct {
	ProductoBase
	FechaExpiracion string
}

func (a Alimento) MostrarInfo() string {

	return fmt.Sprintf(
		"%s | Fecha Expiracion: %s",
		a.ProductoBase.MostrarInfo(),
		a.FechaExpiracion,
	)
}

func NuevoProductoAlimento(
	id int,
	nombre string,
	precio float64,
	cantidad int,
	fechaExp string,
) (Alimento, error) {

	if nombre == "" {
		return Alimento{}, errors.New("El nombre no puede estar vacio")
	}

	if precio <= 0 {
		return Alimento{}, errors.New("El precio debe ser mayor a 0")
	}

	if cantidad < 0 {
		return Alimento{}, errors.New("La cantidad no puede ser negativa")
	}

	producto := Alimento{
		ProductoBase: ProductoBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cantidad,
		},
		FechaExpiracion: fechaExp,
	}

	return producto, nil
}

type Inventario struct {
	Productos []InformacionProducto
}


func (i *Inventario) AgregarProducto(p InformacionProducto) {
	i.Productos = append(i.Productos, p)
}


func (i Inventario) ListarProductos() {

	fmt.Println("===== INVENTARIO =====")

	for _, producto := range i.Productos {
		fmt.Println(producto.MostrarInfo())
	}
}

func main() {

	inventario := Inventario{}

	laptop, err := NuevoProductoElectronico(
		1,
		"Laptop Asus",
		850.50,
		5,
		24,
	)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	leche, err := NuevoProductoAlimento(
		2,
		"Leche vita Roja",
		1.25,
		20,
		"15/07/2026",
	)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	inventario.AgregarProducto(laptop)
	inventario.AgregarProducto(leche)
	inventario.ListarProductos()
}

