# 🔐 GoPassKDBX

**GoPassKDBX** — безопасный, лёгкий менеджер паролей с интерфейсом командной строки (CLI), написанный на Go.

Использует стандартный формат **KDBX v4** (совместимый с KeePass), поэтому базу можно открыть в KeePassXC, KeePassDX (Android), Strongbox (iOS) и других приложениях.

---

## ✨ Возможности

| Функция | Описание |
|---|---|
| 🗂 KDBX v4 | Полная совместимость с экосистемой KeePass |
| 🔒 Атомарная запись | Данные никогда не повредятся при сбое (запись через temp-файл + rename) |
| 🔑 Генератор паролей | Криптографически стойкий генератор с настройкой символов |
| 🔍 Fuzzy-поиск | `get gh` найдёт «GitHub», `ggl` найдёт «Google»; все команды используют fuzzy |
| 🖥 Интерактивный TUI | Полноэкранный интерфейс с поиском в реальном времени (`ui`) |
| 📋 Буфер обмена + таймер | Пароль копируется и автоочищается через 15 сек с обратным отсчётом |
| 👁 Просмотр пароля | Команда `show` выводит запись в терминал; пароль скрыт до `--reveal` |
| 🎨 Цветной вывод | Читаемый интерфейс с цветовым акцентированием |
| 📂 Гибкий путь к базе | Флаг `--db` или переменная окружения `GOPASSKDBX_DB` |
| 🧪 Юнит-тесты | Покрытие пакетов `db` и `gen` |
| 🚀 CI/CD | GitHub Actions: тесты + сборка под Linux/Windows/macOS |

---

## 📂 Структура проекта

```
gopasskdbx/
├── main.go                      # Точка входа
├── go.mod / go.sum
├── Makefile
├── .github/workflows/build.yml  # CI/CD
├── cmd/
│   ├── root.go                  # Корневая команда, флаг --db
│   ├── util.go                  # readSecureInput, zeroBytes
│   ├── create.go                # Создать базу
│   ├── add.go                   # Добавить запись (+ генератор)
│   ├── get.go                   # Скопировать пароль в буфер
│   ├── show.go                  # Показать запись в терминале
│   ├── list.go                  # Список всех записей
│   ├── delete.go                # Удалить запись
│   ├── edit.go                  # Редактировать запись
│   └── ui.go                    # Интерактивный TUI
└── internal/
    ├── db/
    │   ├── db.go                # Работа с KDBX: Open, Save, атомарная запись
    │   ├── fuzzy.go             # Fuzzy-поиск по записям
    │   └── db_test.go
    └── gen/
        ├── password.go          # Генератор паролей
        └── password_test.go
```

---

## 🛠 Установка и сборка

### Требования

- [Go](https://go.dev/dl/) версии 1.22+

### Быстрый старт

```cmd
:: Загрузить зависимости
go mod tidy

:: Собрать (на Windows создаётся gopasskdbx.exe)
go build .

:: Запустить тесты
go test ./...
```

### Через Makefile

```bash
make            # собрать для текущей платформы
make build-all  # кросс-компиляция: Linux, Windows, macOS
make test       # запустить тесты
make clean      # удалить папку build/
```

> 💡 На Windows `make build` автоматически создаёт `build/gopasskdbx.exe`.

---

## 📖 Команды

### Создать базу

```cmd
gopasskdbx.exe create
```

Запрашивает мастер-пароль дважды. Создаёт `mypasswordsdatabase.kdbx`.

> ⚠️ Запомните мастер-пароль — восстановить его невозможно.

---

### Интерактивный TUI

```cmd
gopasskdbx.exe ui
```

Открывает полноэкранный интерфейс с fuzzy-поиском в реальном времени.

```
 🔐 GoPassKDBX  3 записи
─────────────────────────────────────────────────
 Поиск… gh█
─────────────────────────────────────────────────
▶ GitHub                   alice@example.com
  GitLab                   bob@example.com
─────────────────────────────────────────────────
 ↑↓ навигация  •  Enter детали  •  Esc выход / сброс поиска
```

**Управление в списке:**

| Клавиша | Действие |
|---|---|
| Любой символ | Fuzzy-поиск в реальном времени |
| `↑` / `↓` | Навигация по списку |
| `Enter` | Открыть детали записи |
| `Esc` | Сбросить поиск (если есть) / выйти |
| `Ctrl+C` | Выйти |

**Управление в деталях:**

| Клавиша | Действие |
|---|---|
| `r` | Показать / скрыть пароль |
| `c` | Скопировать пароль в буфер |
| `Esc` | Вернуться в список |
| `q` / `Ctrl+C` | Выйти |

> 💡 TUI работает в **Windows Terminal** или **PowerShell 7**. Старый `cmd.exe` не поддерживает полноэкранный режим.

---

### Добавить запись

```cmd
:: Ввести пароль вручную
gopasskdbx.exe add

:: Сгенерировать пароль (20 символов, все классы)
gopasskdbx.exe add --generate

:: Сгенерировать пароль длиной 32 символа без спецсимволов
gopasskdbx.exe add --generate --length 32 --no-special
```

**Флаги генератора:**

| Флаг | Описание |
|---|---|
| `-g`, `--generate` | Сгенерировать случайный пароль |
| `-l`, `--length N` | Длина пароля (по умолчанию: 20) |
| `--no-upper` | Без заглавных букв |
| `--no-digits` | Без цифр |
| `--no-special` | Без спецсимволов |

---

### Список всех записей

```cmd
gopasskdbx.exe list
```

Таблица с номером, сервисом и логином. Пароли не отображаются.

---

### Просмотр записи в терминале

```cmd
:: Пароль скрыт точками
gopasskdbx.exe show github

:: Показать пароль открытым текстом
gopasskdbx.exe show github --reveal
```

Вывод `show --reveal`:

```
  ────────────────────────────────────────
  Сервис:  GitHub
  Логин:   alice@example.com
  Пароль:  MySecret123!
  ────────────────────────────────────────
```

Без `--reveal` пароль отображается как `●●●●●●●●●●●●` — на случай записи экрана или чужого взгляда.

---

### Скопировать пароль в буфер

```cmd
gopasskdbx.exe get github
```

Поиск fuzzy, без учёта регистра: `gh` найдёт «GitHub», `ggl` найдёт «Google».
Если совпадений несколько — откроется меню выбора стрелками.
Пароль копируется в буфер, а через 15 секунд автоматически очищается с обратным отсчётом.

---

### Удалить запись

```cmd
gopasskdbx.exe delete github

:: Без запроса подтверждения
gopasskdbx.exe delete github --force
```

---

### Редактировать запись

```cmd
:: Интерактивное редактирование
gopasskdbx.exe edit github

:: Сгенерировать новый пароль при редактировании
gopasskdbx.exe edit github --generate --length 24
```

Пустой ввод в любом поле сохраняет текущее значение.

---

## ⚙️ Настройки

### Произвольный путь к базе

```cmd
:: Флаг (разово)
gopasskdbx.exe --db C:\vault\work.kdbx list

:: Переменная окружения (на весь сеанс, Windows)
set GOPASSKDBX_DB=C:\vault\work.kdbx
gopasskdbx.exe list
```

```bash
# Переменная окружения (Linux / macOS)
export GOPASSKDBX_DB=~/vault/work.kdbx
./gopasskdbx list
```

---

## 📂 Совместимость

База хранится в файле `.kdbx` и совместима с:

- 💻 **Desktop:** [KeePassXC](https://keepassxc.org/)
- 📱 **Android:** [KeePassDX](https://play.google.com/store/apps/details?id=com.kunzisoft.keepass.free)
- 📱 **iOS:** [Strongbox](https://strongboxsafe.com/)

---

## 🧰 Технологический стек

| Библиотека | Назначение |
|---|---|
| [cobra](https://github.com/spf13/cobra) | CLI-фреймворк |
| [gokeepasslib/v3](https://github.com/tobischo/gokeepasslib) | Формат KDBX и шифрование |
| [bubbletea](https://github.com/charmbracelet/bubbletea) | TUI-фреймворк |
| [lipgloss](https://github.com/charmbracelet/lipgloss) | Стилизация TUI |
| [bubbles](https://github.com/charmbracelet/bubbles) | UI-компоненты (textinput) |
| [fuzzy](https://github.com/sahilm/fuzzy) | Fuzzy-поиск |
| [clipboard](https://github.com/atotto/clipboard) | Буфер обмена |
| [term](https://golang.org/x/term) | Скрытый ввод пароля |
| [color](https://github.com/fatih/color) | Цветной вывод в CLI |
| [survey/v2](https://github.com/AlecAivazis/survey) | Интерактивные меню в CLI |

---

## 📄 Лицензия

MIT License.
