# lol-wikipedia

CLI и Go-библиотека для загрузки статей Википедии, разбиения их на секции и преобразования викитекста в чистый текст или JSON.

## Возможности

- Загрузка сырого викитекста через Wikipedia API.
- Разбиение статьи на секции по заголовкам.
- Нормализованная модель секций: `Index`, `Level`, `Title`, `Slug`, `Raw`, `Text`.
- Очистка викитекста с учётом вложенных шаблонов, сносок, ссылок, файлов и HTML-разметки.
- Фильтрация служебных хвостовых секций (`See also`, `References`, `External links`, `Notes`, `Further reading` и русских аналогов).
- Вывод в чистом текстовом или JSON-формате.
- Выбор отдельных секций по `slug`.

## Использование

```bash
go run . [флаги] [название статьи]
```

Примеры:

```bash
# Чистый текст статьи (по умолчанию)
go run . Whistling

# JSON с полной моделью секций
go run . -format json Whistling

# Без хвостовых секций
go run . -skip-tail Whistling

# Только выбранные секции
go run . -format json -sections=lead,history Whistling

# Другая языковая версия Википедии
go run . -lang ru Кит
```

### Флаги

| Флаг | По умолчанию | Описание |
|---|---|---|
| `-lang` | `en` | Код языковой версии Википедии |
| `-format` | `text` | Формат вывода: `text` или `json` |
| `-skip-tail` | `false` | Исключать служебные хвостовые секции |
| `-sections` | — | Список `slug` секций через запятую |

## Формат JSON

```json
{
  "title": "Whistling",
  "sections": [
    {
      "index": 0,
      "level": 0,
      "title": "",
      "slug": "lead",
      "raw": "{{Short description|...}}\n'''Whistling''' ...",
      "text": "Whistling, without the use of an artificial whistle, ..."
    }
  ]
}
```

- `index` — позиция секции в статье.
- `level` — уровень заголовка (`0` для лида).
- `title` — заголовок секции.
- `slug` — URL-совместимый идентификатор; для лида всегда `lead`.
- `raw` — исходный викитекст секции.
- `text` — очищенный текст секции.

## Конвейер очистки

`CleanWikitext` выполняет преобразования по порядку:

1. Удаление HTML-комментариев.
2. Удаление `<ref>...</ref>` и самозакрывающихся `<ref ... />`.
3. Удаление сбалансированных шаблонов `{{...}}` с учётом вложенности.
4. Обработка `[[...]]`: файлы и категории удаляются, ссылки разворачиваются в подпись или цель.
5. Преобразование внешних ссылок `[https://... текст]` в `текст`.
6. Удаление оставшихся HTML-тегов и разметки `'''` / `''`.
7. Декодирование HTML-сущностей.
8. Нормализация пробелов и пустых строк.

## Использование как библиотеки

```go
package main

import (
	"context"
	"fmt"
	"lol-wikipedia/wiki"
)

func main() {
	client := wiki.New("en")
	raw, err := client.Fetch(context.Background(), "Whistling")
	if err != nil {
		panic(err)
	}

	article := wiki.FinalizeArticle("Whistling", wiki.Parse(raw))

	fmt.Println(article.PlainText(true))

	data, err := article.ToJSON()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))

	selected := article.SelectSections("lead", "history")
	_ = selected
}
```

## Тесты

```bash
go test ./...
```
