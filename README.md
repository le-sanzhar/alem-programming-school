# Alem Programming School — Coursework & Projects

This repository is a collection of projects, exercises, and coursework completed during my time at **Alem Programming School** (2024). It covers the Go foundation curriculum as well as several larger applied projects, including backend services, a mini AWS S3 clone, database work, and a team-led CLI tool.

> Note: these projects reflect my skill level at the time (2024) and are kept as-is, unrefactored, as a record of that work.

---

## ⭐ Featured Projects

### 🧋 Frappuccino
A backend system simulating a coffee shop's inventory, menu, and order management.

- **Stack:** Go, PostgreSQL, Docker & Docker Compose, REST API, JSON
- **Architecture:** Clean layered design — `delivery/http` (handlers) → `service` (business logic) → `repository/postgres` (data access) — with interfaces used for dependency injection between layers.
- **Features:** Inventory CRUD, menu management, order lifecycle (create, update, close, delete), transactional batch order processing, and reporting endpoints (total sales, popular items, ordered item counts with date-range filtering).
- **Run it:** `docker-compose up --build` → API available at `http://localhost:8080`

### 🪣 Triple-S — a mini AWS S3 clone
A simplified reimplementation of **Amazon S3** (part of AWS, Amazon Web Services), exposing an S3-style REST API over local storage.

- **Stack:** Go, REST API, XML (S3-spec-compliant responses), CSV-based metadata
- **Features:** Bucket and object management (create, list, delete), object metadata handling, correct S3-style HTTP semantics (e.g. `409 Conflict` on duplicate bucket names or deleting a non-empty bucket).
- **Run it:** `./triple-s -port 8080 -dir data`

### 🖼️ Bitmap (Team Lead)
A team project for the Foundation Course: a CLI tool for manipulating BMP image files in Go.

- **Role:** Team Lead
- **Team:** Ayan T., Bauyrzhan S., Nargiz S., Yerbol S., Danarbek B.
- **Features:** `header` command (BMP file info) and `apply` command with subcommands — mirror (horizontal/vertical), filters (blue, red, green, negative, pixelate, grayscale, blur), crop, and rotate.
- **Run it:** `./bitmap apply --filter=grayscale source.bmp result.bmp`

---

## 📂 Repository Overview

### Projects
Larger applied/solo projects beyond the foundation curriculum.

| Project | Description |
|---|---|
| [`frappuccino`](./frappuccino) | Coffee shop backend, Go + PostgreSQL + Docker (see above) |
| [`hot-coffee`](./hot-coffee) | Earlier iteration of the coffee shop backend, JSON file storage instead of a database |
| [`triple-s`](./triple-s) | Mini AWS S3 clone (see above) |
| [`bitmap`](./bitmap) | Team-led BMP image editing CLI (see above) |
| [`creditcard`](./creditcard) | CLI tool to validate, generate, and issue credit card numbers, with brand/issuer lookup |
| [`a-library-for-others`](./a-library-for-others) | A small Go library for parsing CSV files |
| [`markov-chain`](./markov-chain) | Text generator using a Markov Chain algorithm, configurable prefix length and output size |

### Games
| Project | Description |
|---|---|
| [`crunch01`](./crunch01) | Console game built in Go (Foundation Course) |
| [`crunch03`](./crunch03) | Console game built in Go, second iteration with its own game logic module |

### SQL / Databases
| Project | Description |
|---|---|
| [`sql-crunch01`](./sql-crunch01) | Library Management System schema and queries in SQLite3 (books, authors, patrons, loans) |
| [`sprint-sql`](./sprint-sql) | Weekly SQL exercises and practice database |

### Bootcamp (Go Foundation)
| Folder | Description |
|---|---|
| [`bootcamp-go-master`](./bootcamp-go-master) | Foundation-level Go exercises: data structures (binary tree, linked list, stack, queue), algorithms (merge sort, Fibonacci, N-Queens, Knight's Tour, a Brainfuck interpreter), Unix-style CLI utilities (`my_cat`, `my_wc`, `my_xxd`, `print_clock`), and shell scripting exercises |

---

## Tech Stack Summary
Go · PostgreSQL · SQLite3 · Docker & Docker Compose · REST APIs · JSON/XML · SQL

---

# Alem Programming School — Учёба и проекты (Русский)

Этот репозиторий — сборник проектов, упражнений и учебных работ, выполненных во время учёбы в **Alem Programming School** (2024). Включает базовый курс по Go, а также несколько более крупных прикладных проектов: бэкенд-сервисы, мини-клон AWS S3, работу с базами данных и командный CLI-проект.

> Примечание: эти проекты отражают уровень навыков на момент выполнения (2024) и оставлены как есть, без рефакторинга — как память о той работе.

---

## ⭐ Основные проекты

### 🧋 Frappuccino
Бэкенд-система, имитирующая управление инвентарём, меню и заказами кофейни.

- **Стек:** Go, PostgreSQL, Docker & Docker Compose, REST API, JSON
- **Архитектура:** Чистая слоистая структура — `delivery/http` (обработчики) → `service` (бизнес-логика) → `repository/postgres` (доступ к данным) — с интерфейсами для dependency injection между слоями.
- **Функции:** CRUD инвентаря, управление меню, жизненный цикл заказа (создание, обновление, закрытие, удаление), транзакционная обработка пакетных заказов, эндпоинты отчётов (продажи, популярные позиции, количество заказанных позиций с фильтрацией по датам).
- **Запуск:** `docker-compose up --build` → API доступен на `http://localhost:8080`

### 🪣 Triple-S — мини-клон AWS S3
Упрощённая реализация **Amazon S3** (часть AWS, Amazon Web Services), REST API в стиле S3 поверх локального хранилища.

- **Стек:** Go, REST API, XML (ответы по спецификации S3), метаданные на CSV
- **Функции:** управление бакетами и объектами (создание, список, удаление), обработка метаданных объектов, корректная S3-семантика HTTP (например, `409 Conflict` при дублировании имени бакета или удалении непустого бакета).
- **Запуск:** `./triple-s -port 8080 -dir data`

### 🖼️ Bitmap (тимлид)
Командный проект курса Foundation: CLI-инструмент для работы с BMP-изображениями на Go.

- **Роль:** тимлид
- **Команда:** Ayan T., Bauyrzhan S., Nargiz S., Yerbol S., Danarbek B.
- **Функции:** команда `header` (информация о BMP-файле) и команда `apply` с подкомандами — mirror (отражение по горизонтали/вертикали), фильтры (blue, red, green, negative, pixelate, grayscale, blur), crop, rotate.
- **Запуск:** `./bitmap apply --filter=grayscale source.bmp result.bmp`

---

## 📂 Обзор репозитория

### Projects
Более крупные прикладные/самостоятельные проекты сверх базовой программы.

| Проект | Описание |
|---|---|
| [`frappuccino`](./frappuccino) | Бэкенд кофейни, Go + PostgreSQL + Docker (см. выше) |
| [`hot-coffee`](./hot-coffee) | Более ранняя версия того же бэкенда, хранение в JSON-файлах вместо БД |
| [`triple-s`](./triple-s) | Мини-клон AWS S3 (см. выше) |
| [`bitmap`](./bitmap) | Командный CLI для редактирования BMP (см. выше) |
| [`creditcard`](./creditcard) | CLI для валидации, генерации и выдачи номеров кредитных карт, с поиском по бренду/эмитенту |
| [`a-library-for-others`](./a-library-for-others) | Небольшая Go-библиотека для парсинга CSV |
| [`markov-chain`](./markov-chain) | Генератор текста на цепях Маркова, настраиваемая длина префикса и объём вывода |

### Games
| Проект | Описание |
|---|---|
| [`crunch01`](./crunch01) | Консольная игра на Go (курс Foundation) |
| [`crunch03`](./crunch03) | Консольная игра на Go, вторая итерация со своим модулем игровой логики |

### SQL / Базы данных
| Проект | Описание |
|---|---|
| [`sql-crunch01`](./sql-crunch01) | Схема и запросы Library Management System на SQLite3 (книги, авторы, читатели, займы) |
| [`sprint-sql`](./sprint-sql) | Еженедельные SQL-упражнения и учебная база данных |

### Bootcamp (основы Go)
| Папка | Описание |
|---|---|
| [`bootcamp-go-master`](./bootcamp-go-master) | Базовые упражнения по Go: структуры данных (бинарное дерево, связный список, стек, очередь), алгоритмы (сортировка слиянием, Фибоначчи, N-ферзей, задача о ходе коня, интерпретатор Brainfuck), Unix-подобные CLI-утилиты (`my_cat`, `my_wc`, `my_xxd`, `print_clock`), упражнения по shell-скриптингу |

---

## Стек технологий
Go · PostgreSQL · SQLite3 · Docker & Docker Compose · REST APIs · JSON/XML · SQL
