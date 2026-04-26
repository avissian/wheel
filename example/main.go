// Пример: генерация трёх вариантов GIF в каталог img/.
package main

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/avissian/wheel"
)

func main() {
	items := []wheel.Participant{
		{Label: "Алиса", Hits: 0},
		{Label: "Боб", Hits: 15},
		{Label: "Пётр", Hits: 0},
		{Label: "Владимир", Hits: 0},
		{Label: "Достаточно длинная подпись, которая должна влезть", Hits: 0},
		{Label: "Ещё кто-то", Hits: 0},
		{Label: "Последний вариант", Hits: 0},
	}

	out := func(name string) string {
		return filepath.Join("img", name)
	}

	winner1, err := wheel.GenerateWheelGIF(items, out("wheel_AnimClassic.gif"), wheel.AnimClassic)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Победитель: %s\n", winner1)

	winner2, err := wheel.GenerateWheelGIF(items, out("wheel_AnimInnerSpin.gif"), wheel.AnimInnerSpin)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Победитель: %s\n", winner2)

	winner3, err := wheel.GenerateWheelGIF(items, out("wheel_AnimSlotMachine.gif"), wheel.AnimSlotMachine)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Победитель: %s\n", winner3)
}
