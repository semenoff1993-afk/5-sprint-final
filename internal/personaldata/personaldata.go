package personaldata

import "fmt"

// Personal содержит персональные данные пользователя.
type Personal struct {
	Name   string  // Имя пользователя
	Weight float64 // Вес пользователя (кг)
	Height float64 // Рост пользователя (м)
}

// Print выводит данные структуры Personal на экран.
func (p Personal) Print() {
	fmt.Printf("Имя: %s\n", p.Name)
	fmt.Printf("Вес: %.2f\n", p.Weight)
	fmt.Printf("Рост: %.2f\n", p.Height)
}
