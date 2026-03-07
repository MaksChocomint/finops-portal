# FinOps Portal

Полноценное fullstack-приложение (`React + Go + PostgreSQL`) для портфолио с вымышленной продуктовой доменной моделью и приближенной к production архитектурой.

## Возможности
- JWT-аутентификация и роли (`admin`, `manager`, `analyst`, `developer`)
- Дашборд финансовых и операционных метрик
- План/факт, каталог метрик и редактирование
- Импорт метрик из JSON с логом импортов
- Центр алертов и отметка прочтения
- Регламентные задачи со сменой статусов
- Доска тикетов + комментарии
- Экспорт отчета в CSV
- Предзаполненные демо-данные в БД

## Технологический стек
- Frontend: React 18, Vite, TypeScript, Zustand
- Backend: Go 1.23, Gin, pgx, JWT
- База данных: PostgreSQL 16
- Инфраструктура: Docker Compose

## Архитектура проекта
### Frontend (FSD)
- `src/app` — инициализация приложения и провайдеры
- `src/pages` — страницы-оркестраторы (композиция виджетов)
- `src/widgets` — крупные UI-блоки страницы
- `src/entities` — доменные сущности и их модели
- `src/shared` — переиспользуемая инфраструктура (`api`, `i18n`, `lib`, `config`)

### Backend (слоистая архитектура)
- `cmd/server` — точка входа и wiring зависимостей
- `internal/domain` — доменные модели и ошибки
- `internal/application` — use-case сервисы (бизнес-правила)
- `internal/infrastructure` — адаптеры инфраструктуры (PostgreSQL, JWT)
- `internal/interfaces/http` — delivery-слой (роутинг, middleware, handlers)
- `internal/db` — bootstrap/migrations/seed базы данных

## Быстрый запуск (Docker)
1. Скопировать env:
   ```bash
   cp .env.example .env
   ```
2. Запустить сервисы:
   ```bash
   docker compose up --build
   ```
3. Открыть приложение:
   - `http://localhost:4173`
4. Проверить API:
   - `http://localhost:8080/health`

## Демо-доступ
- `admin@finops.local / admin123`
- `manager@finops.local / manager123`
- `analyst@finops.local / analyst123`

## Локальная разработка
### Backend
```bash
cd api
go mod tidy
go run ./cmd/server
```

### Frontend
```bash
cd web
npm install
npm run dev
```

## Основные API-эндпоинты
- `POST /auth/login`
- `GET /dashboard/my-day`
- `GET /metrics`
- `POST /metrics/import`
- `GET /metrics/catalog`
- `PATCH /metrics/:code/catalog`
- `GET /metrics/plan-fact`
- `GET /imports`
- `GET /alerts`
- `PATCH /alerts/:id/read`
- `GET /process-tasks`
- `PATCH /process-tasks/:id/status`
- `GET /tickets`
- `POST /tickets`
- `PATCH /tickets/:id/status`
- `GET /tickets/:id/comments`
- `POST /tickets/:id/comments`
- `GET /reports/metrics.csv`

## Примечание
- Схема БД и сидирование выполняются автоматически при запуске API.
