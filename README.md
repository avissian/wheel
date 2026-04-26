# wheel

Исходники: [github.com/avissian/wheel](https://github.com/avissian/wheel).

Пакет для Go, который строит анимированные GIF «колеса фортуны»: веса участников по количеству выпадений, чем больше раз уже выпадал (Hits) человек, тем меньше вероятность выпасть в следующий раз, случайный выбор победителя и три визуальных стиля. На обоих "колёсах" размер сектора соответствует вероятности попадания, у "барабана" фиксированная высота секторов.

## Анимации

| `AnimClassic` | `AnimInnerSpin` | `AnimSlotMachine` |
| --- | --- | --- |
| ![Classic](example/img/wheel_AnimClassic.gif) | ![Inner spin](example/img/wheel_AnimInnerSpin.gif) | ![Slot machine](example/img/wheel_AnimSlotMachine.gif) |

*Колесо вращается, стрелка сверху* | *Секторы неподвижны, вращается внутренняя стрелка* | *Вертикальный барабан, победитель в центре рамки*

## Установка

```text
go get github.com/avissian/wheel
```

## Использование

```go
import "github.com/avissian/wheel"

items := []wheel.Participant{
	{Label: "Анна", Hits: 0},
	{Label: "Борис", Hits: 2},
}
winner, err := wheel.GenerateWheelGIF(items, "out.gif", wheel.AnimClassic)
if err != nil { /* ... */ }
_ = winner
```

- **`Participant`**: `Label` — подпись, `Hits` — сколько раз уже выигрывал; чем больше `Hits`, тем меньше вес сектора: `1 / (Hits + 3)` (см. `weightBase` в [weights.go](weights.go)).
- **`AnimationType`**: `AnimClassic`, `AnimInnerSpin`, `AnimSlotMachine`, либо `AnimationTypes()` для перебора всех вариантов.
- **`GenerateWheel`** — тот же расчёт, но возвращает `*image/gif.GIF` в памяти; **`GenerateWheelGIF`** — сразу пишет файл.

## Демо и картинки для репозитория

```text
cd example
go run .
```

GIF’ы в `example/img/` можно пересобрать этой командой; те же файлы подключены в README выше (пути рассчитаны на **корень репозитория** = этот каталог).

Перед тегом релиза в `example/go.mod` укажите реальную версию библиотеки вместо `replace github.com/avissian/wheel => ../` (как в любом [вложенном модуле](https://github.com/golang/go/wiki/Modules#what-is-a-multi-module-repository) при публикации).

## Требования

Go 1.26+ (см. `go.mod`).

## Зависимости

[`gg`](https://github.com/fogleman/gg), `golang.org/x/image`, freetype (через `github.com/golang/freetype`).
